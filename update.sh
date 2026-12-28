#!/usr/bin/env bash
# ==============================================================================
# update.sh — Zero-Data-Loss Update Script für Schul-Orga
# ==============================================================================
# Hausmuster aus dem Bibliothek-Projekt — gleicher Name, gleicher Ablauf in
# allen Projekten (bibliothek, schul-orga, inventur): ./update.sh
#
# Ablauf:
#   1. pg_dump Backup mit Zeitstempel → ./backups/
#   2. git pull (neuesten Code holen); ist dieses Skript selbst neu, läuft die neue Fassung weiter
#   3. Postgres und die Grundlagen des Programms auffrischen, bauen, starten
#   4. Health-Check + Abgleich: läuft wirklich der neue Commit?
#   5. Backups älter als 30 Tage werden automatisch gelöscht (die des Dienstes pg-backup regelt er selbst)
#   6. Docker-Build-Cache älter als 7 Tage und abgelöste Images werden aufgeräumt
#   7. Der Wächter (waechter.sh) steht in cron
# ==============================================================================
set -euo pipefail

# ── Die Klammer um alles ───────────────────────────────────────────────────────
# Dieses Skript überschreibt sich in Schritt 2 per git pull SELBST, während es
# läuft. Bash liest Skripte häppchenweise nach Dateiposition — ändert sich die
# Datei unterwegs, führt bash Bruchstücke aus oder stirbt mit einem Syntaxfehler
# mitten im Deploy (in der Bibliothek am 11.08.2026 nachgestellt). { ... } ist
# EIN zusammengesetzter Befehl: bash parst ihn komplett, bevor die erste Zeile
# läuft — ab da ist die Datei auf der Platte gleichgültig. Das exit steht
# bewusst INNERHALB der Klammer.
{

# ── Konfiguration ─────────────────────────────────────────────────────────────
PROJEKT_DIR="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${PROJEKT_DIR}/docker-compose.prod.yml"
BACKUP_DIR="${PROJEKT_DIR}/backups"
BACKUP_RETENTION_DAYS=30
BUILD_CACHE_RETENTION_HOURS=168

DB_CONTAINER="school-calendar-db"
APP_CONTAINER="school-calendar-app"

# DB-Zugangsdaten aus .env.prod (dieselbe Quelle wie docker-compose.prod.yml),
# mit den Compose-Defaults als Fallback — keine zweite Wahrheit über Namen.
ENV_FILE="${PROJEKT_DIR}/.env.prod"
DB_USER="$( [ -f "${ENV_FILE}" ] && sed -n 's/^DB_USER=//p' "${ENV_FILE}" | tail -1 || true )"
DB_NAME="$( [ -f "${ENV_FILE}" ] && sed -n 's/^DB_NAME=//p' "${ENV_FILE}" | tail -1 || true )"
DB_USER="${DB_USER:-planer_user}"
DB_NAME="${DB_NAME:-schulplaner_db}"
APP_URL="$( [ -f "${ENV_FILE}" ] && sed -n 's/^APP_URL=//p' "${ENV_FILE}" | tail -1 || true )"

# Alle Werte aus .env.prod, auch die, die docker-compose.prod.yml selbst einsetzt.
COMPOSE=(docker compose -f "${COMPOSE_FILE}")
[ -f "${ENV_FILE}" ] && COMPOSE=(docker compose --env-file "${ENV_FILE}" -f "${COMPOSE_FILE}")
# UPDATE_VORHER setzt nur dieses Skript selbst, wenn es nach git pull mit seiner neuen Fassung weitermacht.
VORHER="${UPDATE_VORHER:-$(git -C "${PROJEKT_DIR}" rev-parse HEAD 2>/dev/null || echo '')}"

TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
BACKUP_FILE="${BACKUP_DIR}/backup_${TIMESTAMP}.sql.gz"

# ── Farben für Ausgabe ────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m'

log_info()    { echo -e "${BLUE}[INFO]${NC}  $*"; }
log_ok()      { echo -e "${GREEN}[OK]${NC}    $*"; }
log_warn()    { echo -e "${YELLOW}[WARN]${NC}  $*"; }
log_error()   { echo -e "${RED}[ERROR]${NC} $*" >&2; }
log_step()    { echo -e "\n${BOLD}══════════════════════════════════════════════════${NC}"; echo -e "${BOLD}  $*${NC}"; echo -e "${BOLD}══════════════════════════════════════════════════${NC}"; }

# ── Rollback-Anleitung ausgeben ───────────────────────────────────────────────
print_rollback_instructions() {
    echo ""
    log_error "╔══════════════════════════════════════════════════════════════╗"
    log_error "║           UPDATE FEHLGESCHLAGEN — ROLLBACK-ANLEITUNG        ║"
    log_error "╚══════════════════════════════════════════════════════════════╝"
    echo ""
    echo -e "${YELLOW}Das letzte erfolgreiche Backup:${NC}"
    echo -e "  ${BOLD}${BACKUP_FILE}${NC}"
    echo ""
    echo -e "${YELLOW}Zurück zum Stand vor dem Update, in dieser Reihenfolge:${NC}"
    echo ""
    echo -e "  ${BOLD}1. Datenbank:${NC}"
    echo "     ./scripts/wiederherstellen.sh --ohne-start \"${BACKUP_FILE}\""
    echo ""
    echo -e "  ${BOLD}2. Programm:${NC}"
    echo "     git reset --hard ${VORHER}"
    echo "     ${COMPOSE[*]} up -d --build"
    echo ""
}

# ── Schritt 0: Voraussetzungen prüfen ────────────────────────────────────────
log_step "Schritt 0: Voraussetzungen prüfen"

if ! command -v docker &>/dev/null; then
    log_error "Docker ist nicht installiert oder nicht im PATH."
    exit 1
fi

if ! docker info &>/dev/null; then
    log_error "Docker-Daemon ist nicht erreichbar. Bitte starten: sudo systemctl start docker"
    exit 1
fi

if ! docker ps --filter "name=${DB_CONTAINER}" --filter "status=running" --format '{{.Names}}' | grep -q "${DB_CONTAINER}"; then
    log_warn "DB-Container '${DB_CONTAINER}' läuft nicht. Backup wird übersprungen."
    SKIP_BACKUP=true
else
    SKIP_BACKUP=false
fi

mkdir -p "${BACKUP_DIR}"
log_ok "Voraussetzungen erfüllt."

# ── Schritt 1: Datenbank-Backup ───────────────────────────────────────────────
log_step "Schritt 1: Datenbank-Backup erstellen"

if [ "${SKIP_BACKUP}" = "true" ]; then
    log_warn "Backup übersprungen (DB-Container läuft nicht)."
else
    log_info "Erstelle Backup → ${BACKUP_FILE}"

    # umask im Subshell, NICHT chmod danach: Der Dump enthält personenbezogene
    # Daten im Klartext; mit nachgereichtem chmod läge die Datei kurzzeitig für
    # alle lesbar auf der Platte. (Der pg-backup-Sidecar liefert zusätzlich die
    # regelmäßigen Backups — dieses hier gehört fest zum Update.)
    if (umask 077; docker exec "${DB_CONTAINER}" pg_dump -U "${DB_USER}" -d "${DB_NAME}" --no-password \
        | gzip > "${BACKUP_FILE}"); then

        BACKUP_SIZE="$(du -sh "${BACKUP_FILE}" | cut -f1)"
        log_ok "Backup erfolgreich: ${BACKUP_FILE} (${BACKUP_SIZE})"
    else
        log_error "pg_dump ist fehlgeschlagen! Update wird abgebrochen."
        rm -f "${BACKUP_FILE}"
        exit 1
    fi
fi

# ── Schritt 2: Neuesten Code holen ────────────────────────────────────────────
log_step "Schritt 2: Code aktualisieren (git pull)"

if [ -d "${PROJEKT_DIR}/.git" ]; then
    cd "${PROJEKT_DIR}"
    log_info "Führe git pull aus..."
    if ! git pull; then
        log_error "git pull ist fehlgeschlagen. Es hat sich nichts geändert, die Anwendung läuft weiter."
        # Meist hat jemand hier auf dem Server eine Datei geändert, die auch das Update ändert (24.12.2026).
        GEAENDERT="$(git diff --name-only HEAD | paste -sd ' ' -)"
        if [ -n "${GEAENDERT}" ]; then
            log_error "Auf diesem Server von Hand geändert: ${GEAENDERT}"
            log_error "Beiseitelegen und noch einmal (zurückholen ginge mit git stash pop):"
            log_error "  git stash && ./update.sh"
        fi
        exit 1
    fi
    log_ok "Code aktualisiert."
    # Sonst wirkten neue Schritte erst beim übernächsten Update: Diese Fassung hat bash schon ganz gelesen.
    if [ -z "${UPDATE_VORHER:-}" ] && [ -n "${VORHER}" ] && ! git diff --quiet "${VORHER}" HEAD -- update.sh; then
        log_info "Auch dieses Skript ist neu. Es geht mit der neuen Fassung weiter."
        UPDATE_VORHER="${VORHER}" exec "${PROJEKT_DIR}/update.sh"
    fi
else
    log_warn ".git-Verzeichnis nicht gefunden — git pull übersprungen."
    log_warn "Bitte Code manuell aktualisieren, bevor du dieses Skript ausführst."
fi

# ── Schritt 3: Container neu bauen und starten ────────────────────────────────
log_step "Schritt 3: Docker-Container neu bauen und starten"

# Fehlerbehebungen in Postgres 15, im Sicherungsdienst und in den Grundlagen unseres Images kommen nur
# mit, wenn jemand sie holt. Die Fassungen selbst bleiben, wie sie in den Dateien stehen.
if ! "${COMPOSE[@]}" pull --quiet db pg-backup upload-init; then
    log_warn "Postgres und Sicherungsdienst ließen sich nicht auffrischen. Es geht mit den vorhandenen weiter."
fi

# Der Commit wandert als Build-Argument ins Image (Dockerfile: ARG/ENV GIT_COMMIT)
# und wird in Schritt 4b dagegen geprüft.
GIT_COMMIT="$(git rev-parse HEAD 2>/dev/null || echo '')"
export GIT_COMMIT

if ! "${COMPOSE[@]}" build --pull app; then
    log_warn "Mit aufgefrischten Grundlagen ging es nicht. Neuer Versuch mit den vorhandenen."
fi
log_info "Führe docker compose up -d --build aus..."
if "${COMPOSE[@]}" up -d --build; then
    log_ok "Container erfolgreich neu gestartet."
else
    log_error "docker compose up ist fehlgeschlagen!"
    print_rollback_instructions
    exit 1
fi

# ── Schritt 4: Health-Check ───────────────────────────────────────────────────
log_step "Schritt 4: Warte auf Gesundheitsprüfung"

HEALTH_TIMEOUT=120

# Zwei Quellen, weil keine für sich allein genügt: Der Docker-Healthcheck ist die
# genauere Auskunft, braucht aber Anlauf; /api/health beantwortet die Frage, auf
# die es ankommt — kommt jemand rein? (Lehre aus der Bibliothek, 06.08.2026:
# eine Ein-Quellen-Prüfung meldete zwei gesunde Updates als fehlgeschlagen.)
docker_health() {
    local status
    status="$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}ohne-healthcheck{{end}}' \
        "${APP_CONTAINER}" 2>/dev/null | head -1)"
    echo "${status:-unbekannt}"
}

# HTTP-Gegenprobe im Container: Der Port kommt aus dessen eigener Umgebung,
# damit hier keine zweite Wahrheit über die Portnummer entsteht.
app_antwortet() {
    local port
    port="$(docker inspect --format='{{range .Config.Env}}{{println .}}{{end}}' "${APP_CONTAINER}" 2>/dev/null |
        sed -n 's/^PORT=//p' | head -1)"
    [ -n "${port}" ] || return 1
    docker exec "${APP_CONTAINER}" wget --no-verbose --tries=1 --spider \
        "http://127.0.0.1:${port}/api/health" >/dev/null 2>&1
}

log_info "Warte auf die Anwendung (max. ${HEALTH_TIMEOUT} Sekunden)..."
WAIT=0
while true; do
    STATUS="$(docker_health)"
    if [ "${STATUS}" = "healthy" ]; then
        log_ok "Anwendung ist healthy und läuft."
        break
    fi
    if app_antwortet; then
        log_ok "Anwendung antwortet auf /api/health (Docker-Status: ${STATUS})."
        break
    fi

    sleep 3
    WAIT=$((WAIT + 3))
    if [ ${WAIT} -ge ${HEALTH_TIMEOUT} ]; then
        log_error "Anwendung meldet sich nach ${HEALTH_TIMEOUT}s weder als healthy noch über /api/health."
        log_error "Zustand:  docker inspect --format='{{json .State.Health}}' ${APP_CONTAINER}"
        log_error "Logs:     docker logs ${APP_CONTAINER} --tail 50"
        echo ""
        docker logs "${APP_CONTAINER}" --tail 20 2>&1 | sed 's/^/    /'
        print_rollback_instructions
        exit 1
    fi
    log_info "  ... noch ${WAIT}s gewartet (Docker-Status: ${STATUS})"
done

# ── Schritt 4b: Läuft auch WIRKLICH der neue Stand? ──────────────────────────
# Gesund heißt nicht aktuell (Lehre aus der Bibliothek, 11.08.2026: gesundes
# Image, aber zehn Stunden alt). Diese Prüfung stellt die richtige Frage:
# Läuft der Container aus DEM Commit, der gerade im Arbeitsverzeichnis liegt?
log_step "Schritt 4b: Läuft der Container aus diesem Commit?"

ERWARTET="$(git rev-parse HEAD 2>/dev/null || echo '')"
IM_IMAGE="$(docker exec "${APP_CONTAINER}" printenv GIT_COMMIT 2>/dev/null || echo '')"

if [ -z "${ERWARTET}" ]; then
    log_warn "Kein git-Arbeitsverzeichnis — Abgleich nicht möglich."
elif [ -z "${IM_IMAGE}" ]; then
    # Beim allerersten Deploy nach dieser Änderung ist das der Normalfall: Das
    # laufende Image stammt noch aus der Zeit vor dem Build-Argument.
    log_warn "Das Image trägt keinen Commit — vermutlich noch von vor dieser Neuerung."
    log_warn "Beim nächsten Update ist der Abgleich scharf."
elif [ "${IM_IMAGE}" = "${ERWARTET}" ]; then
    log_ok "Container läuft aus ${ERWARTET:0:7} — Arbeitsverzeichnis und Image stimmen überein."
else
    log_error "Der Container läuft NICHT aus dem aktuellen Stand."
    log_error "  Arbeitsverzeichnis: ${ERWARTET:0:7}"
    log_error "  laufendes Image:    ${IM_IMAGE:0:7}"
    log_error "Erneut versuchen mit:  ${COMPOSE[*]} build --no-cache && ${COMPOSE[*]} up -d"
    exit 1
fi

# ── Schritt 5: Alte Backups aufräumen ─────────────────────────────────────────
log_step "Schritt 5: Alte Backups aufräumen (älter als ${BACKUP_RETENTION_DAYS} Tage)"

# Auch die ungepackten von früher (backup_….sql): Sie enthalten dieselben persönlichen Daten.
DELETED=$(find "${BACKUP_DIR}" -maxdepth 1 \( -name "backup_*.sql.gz" -o -name "backup_*.sql" \) -mtime "+${BACKUP_RETENTION_DAYS}" -print -delete 2>/dev/null | wc -l | tr -d ' ')

if [ "${DELETED}" -gt 0 ]; then
    log_ok "${DELETED} altes Backup/s gelöscht."
else
    log_info "Keine alten Backups zum Löschen gefunden."
fi

REMAINING=$(find "${BACKUP_DIR}" -maxdepth 1 -name "backup_*.sql.gz" 2>/dev/null | wc -l | tr -d ' ')
log_info "${REMAINING} Backup/s verbleiben in ${BACKUP_DIR}/"

# ── Schritt 6: Docker-Build-Cache aufräumen ───────────────────────────────────
log_step "Schritt 6: Docker-Build-Cache aufräumen (älter als ${BUILD_CACHE_RETENTION_HOURS}h)"

# Bewusst NICHT `docker system prune` und erst recht kein `docker volume prune`:
# Auf diesem Server liegen die benannten Volumes der anderen Anwendungen
# (bibliothek, inventur) — ein Volume-Prune löschte sie. Nur Build-Cache-
# Schichten, die seit einer Woche niemand angefasst hat, fallen weg; der Cache
# des gerade gebauten Images bleibt, das nächste Update bleibt schnell.
FREI_VORHER="$(df -Pk / | awk 'NR==2 {print $4}')"

# Ein fehlgeschlagenes Aufräumen darf ein geglücktes Update NICHT zum Fehler machen.
if docker builder prune -af --filter "until=${BUILD_CACHE_RETENTION_HOURS}h" >/dev/null 2>&1; then
    FREI_NACHHER="$(df -Pk / | awk 'NR==2 {print $4}')"
    BEFREIT_MB=$(( (FREI_NACHHER - FREI_VORHER) / 1024 ))
    if [ "${BEFREIT_MB}" -gt 0 ]; then
        log_ok "Build-Cache aufgeräumt: ${BEFREIT_MB} MB frei geworden."
    else
        log_info "Build-Cache aufgeräumt: nichts Altes vorhanden."
    fi
else
    log_warn "Build-Cache konnte nicht aufgeräumt werden — das Update selbst ist davon unberührt."
fi
# Was die neuen Images ablösen, hat keinen Namen mehr. Benannte Images, auch die der anderen
# Anwendungen, und alle Volumes bleiben.
docker image prune -f >/dev/null 2>&1 || true
log_info "Speicher auf /: $(df -h / | awk 'NR==2 {print $4}') frei ($(df -h / | awk 'NR==2 {print $5}') belegt)"

# ── Schritt 7: Wächter ────────────────────────────────────────────────────────
log_step "Schritt 7: Wächter in cron"

# Eine eigene Datei, nicht die Tabelle von root: Darin stehen auch Einträge der anderen Anwendungen.
CRON_DATEI="${CRON_DATEI:-/etc/cron.d/schul-orga}"
CRON_ZEILE="*/5 * * * * root ${PROJEKT_DIR}/waechter.sh 2>&1 | logger -t schul-orga"
if [ "$(cat "${CRON_DATEI}" 2>/dev/null)" = "${CRON_ZEILE}" ]; then
    log_ok "Der Wächter schaut alle fünf Minuten nach."
elif [ -w "$(dirname "${CRON_DATEI}")" ] && echo "${CRON_ZEILE}" > "${CRON_DATEI}" && chmod 644 "${CRON_DATEI}"; then
    log_ok "Der Wächter schaut ab jetzt alle fünf Minuten nach. Ob seine Mails ankommen: ./waechter.sh --probe"
else
    log_warn "Der Wächter ließ sich nicht eintragen. Als root:  echo '${CRON_ZEILE}' > ${CRON_DATEI}"
fi

# ── Fertig ────────────────────────────────────────────────────────────────────
echo ""
log_ok "══════════════════════════════════════════════════"
log_ok "  UPDATE ERFOLGREICH ABGESCHLOSSEN"
log_ok "══════════════════════════════════════════════════"
echo ""
# Mit APP_URL beginnt jeder Link in einer E-Mail. Antwortet dort niemand, führen sie ins Leere.
if [ -n "${APP_URL}" ] && curl -fsS --max-time 15 "${APP_URL}/api/health" >/dev/null 2>&1; then
    log_info "Anwendung erreichbar unter: ${APP_URL}"
else
    log_warn "Unter APP_URL (${APP_URL:-leer}) antwortet Schul-Orga nicht. Damit führen die Links in allen"
    log_warn "E-Mails ins Leere. Bitte APP_URL in .env.prod berichtigen, dann:"
    log_warn "  ${COMPOSE[*]} up -d"
fi
echo ""

exit 0
}
