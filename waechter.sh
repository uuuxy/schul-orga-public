#!/usr/bin/env bash
# waechter.sh – schaut alle fünf Minuten nach Schul-Orga und schreibt eine Mail, wenn etwas nicht
# stimmt. ./update.sh trägt ihn in cron ein. Ob seine Mails ankommen: ./waechter.sh --probe
#
# Docker startet neu, was abstürzt, aber nicht, was hängt, und niemand erfährt davon. Geprüft wird:
#   - Programm und Datenbank: Was beim zweiten Blick noch hängt, startet der Wächter neu. Beim dritten
#     kommt eine Mail, und noch eine, sobald alles wieder läuft. Was steht, rührt er nicht an: Wer
#     eine Sicherung einspielt, hat das Programm angehalten und braucht die Datenbank für sich.
#   - die Sicherungen: Alle vier Stunden kommt eine; nach neun fehlen zwei. Die neueste muss ganz sein.
#   - die Platte: Ist sie voll, kann die Datenbank nichts mehr speichern.
#   - das Alter von Postgres und Caddy, und ob der Server auf einen Neustart wartet: Sonst bleiben
#     bekannte Lücken offen, ohne dass es jemand merkt.
# Jede Mail kommt einmal, bis ihr Grund behoben ist. Sie geht an WAECHTER_AN aus .env.prod, sonst an
# den Ersten in ADMIN_EMAILS. Geht das Versandkonto selbst nicht, steht das im Programm bei den Anträgen.
#
# WURZEL setzt nur die Probe (scripts/waechter-test.sh): Dort liegen dann /proc und /var/run.
set -euo pipefail
cd "$(dirname "$0")"

STAND=.waechter # von Lauf zu Lauf: wie oft hintereinander gestört und was schon gemeldet ist
SICHERUNG_MINUTEN=540
PLATTE_PROZENT=90
ALT_TAGE=120
NEUSTART_TAGE=30

# Ein Wert aus .env.prod, mit oder ohne Anführungszeichen; die Datei wird nicht ausgeführt.
wert() { sed -n "s/^$1=//p" .env.prod | tail -1 | sed -e 's/^"\(.*\)"$/\1/' -e "s/^'\(.*\)'$/\1/"; }
maskiert() { sed 's/[\\"]/\\&/g'; }
docker() { timeout 60 docker "$@"; } # antwortet Docker nicht, stauen sich keine Läufe

# melde BETREFF TEXT – über das Versandkonto des Programms und wie dieses nur verschlüsselt (STARTTLS).
# Das Passwort bekommt curl nicht als Argument: Das sähe jeder in der Liste der Prozesse.
melde() {
    local an von host unsicher=()
    an="$(wert WAECHTER_AN)"
    an="${an:-$(wert ADMIN_EMAILS | cut -d, -f1 | tr -d ' ')}"
    von="$(wert SMTP_FROM | sed 's/.*<\(.*\)>.*/\1/')"
    host="$(wert SMTP_HOST)"
    if [ -z "$an" ] || [ -z "$von" ] || [ -z "$host" ]; then
        echo "Keine Mail möglich, in .env.prod fehlt SMTP_HOST, SMTP_FROM oder ADMIN_EMAILS: $1" >&2
        return 1
    fi
    [ "$(wert SMTP_SKIP_VERIFY)" = true ] && unsicher=(--insecure)
    if printf '%s\n' "From: Schul-Orga <$von>" "To: $an" \
        "Subject: =?UTF-8?B?$(printf %s "$1" | base64 | tr -d '\n')?=" \
        "Date: $(LC_ALL=C date -R)" "Message-ID: <waechter.$(date +%s).$$@${von#*@}>" \
        "Auto-Submitted: auto-generated" "MIME-Version: 1.0" \
        "Content-Type: text/plain; charset=UTF-8" "Content-Transfer-Encoding: 8bit" "" "$2" |
        curl --silent --show-error --max-time 60 --url "smtp://$host:$(wert SMTP_PORT)" --ssl-reqd \
            ${unsicher[@]+"${unsicher[@]}"} --crlf --mail-from "$von" --mail-rcpt "$an" --upload-file - \
            --config <(printf 'user = "%s:%s"\n' "$(wert SMTP_USER | maskiert)" "$(wert SMTP_PASS | maskiert)"); then
        echo "Mail verschickt: $1"
    else
        echo "Mail ging nicht hinaus: $1" >&2
        return 1
    fi
}

if [ "${1:-}" = --probe ]; then
    melde "Schul-Orga: Probe vom Wächter" "Diese Mail kommt vom Wächter auf dem Server. Kommt sie an, kommt im Ernstfall auch seine Warnung an."
    exit
fi

touch "$STAND"
BLICKE="$(sed -n 's/^blicke=//p' "$STAND")"
BLICKE="${BLICKE:-0}"
GEMELDET=""
# Auch wenn unterwegs etwas scheitert: Was gemeldet ist, bleibt gemerkt, sonst käme alle fünf Minuten Post.
trap 'printf "blicke=%s\n%s" "$BLICKE" "$GEMELDET" >"$STAND.neu" && mv "$STAND.neu" "$STAND"' EXIT

schon_gemeldet() { grep -qx "$1" "$STAND"; }
# einmal GRUND BETREFF TEXT – ging die Mail nicht hinaus, versucht es der nächste Lauf wieder.
einmal() { if schon_gemeldet "$1" || melde "$2" "$3"; then GEMELDET+="$1"$'\n'; fi; }

# ── Programm und Datenbank ───────────────────────────────────────────────────
gestoert="" haengt="" startet=""
for c in school-calendar-db school-calendar-app; do
    z="$(docker inspect -f '{{.State.Status}}{{if .State.Health}} {{.State.Health.Status}}{{end}}' "$c" 2>/dev/null)" || z="nicht zu finden"
    case "$z" in
    "running healthy") ;;
    "running starting") startet=ja ;; # noch kein Urteil: Auch wer immer wieder abstürzt, startet gerade
    *) gestoert+="  $c: $z"$'\n' ;;
    esac
    [ "$z" != "running unhealthy" ] || haengt+=" $c"
done
if [ -n "$gestoert" ]; then
    BLICKE=$((BLICKE + 1))
    echo "Gestört, Blick $BLICKE: $(tr -s ' \n' ' ' <<<"$gestoert")"
    if [ "$BLICKE" -eq 2 ]; then
        for c in $haengt; do echo "Neustart: $c" && docker restart "$c" >/dev/null || true; done
    elif [ "$BLICKE" -ge 3 ]; then
        einmal gestoert "Schul-Orga ist gestört" "Seit mindestens $(((BLICKE - 1) * 5)) Minuten läuft nicht alles, wie es soll:

$gestoert
Von selbst hat es sich nicht behoben. Nachsehen auf dem Server:
  docker logs --tail 50 school-calendar-app
  docker logs --tail 50 school-calendar-db
Was zu tun ist, steht in docs/BETRIEB.md, Abschnitt 8."
    fi
elif [ -n "$startet" ]; then
    ! schon_gemeldet gestoert || GEMELDET+=$'gestoert\n'
else
    BLICKE=0
    if schon_gemeldet gestoert; then
        melde "Schul-Orga läuft wieder" "Programm und Datenbank laufen wieder." || GEMELDET+=$'gestoert\n'
    fi
fi

# ── Sicherungen ──────────────────────────────────────────────────────────────
# Seit zwei Minuten unverändert: Die, an der gerade geschrieben wird, ist noch nicht ganz.
neueste="$(find backups/last -type f -name '*.sql.gz' -mmin "-$SICHERUNG_MINUTEN" -mmin +2 2>/dev/null | sort | tail -1)" || true
sicherung=""
if [ -n "$neueste" ]; then
    gunzip -c "$neueste" 2>/dev/null | tail -5 | grep -q "PostgreSQL database dump complete" ||
        sicherung="Die neueste Sicherung ist unvollständig: $neueste"
elif [ -n "$(find .env.prod -mmin "+$SICHERUNG_MINUTEN")" ]; then # sonst gerade erst eingerichtet
    sicherung="Seit neun Stunden ist keine Sicherung der Datenbank dazugekommen. Alle vier Stunden sollte eine kommen."
fi
[ -z "$sicherung" ] || einmal sicherung "Schul-Orga: Sicherung fehlt" "$sicherung

Nachsehen auf dem Server, im Ordner $PWD:
  ls -l backups/last
  docker logs --tail 50 schul-orga-pg-backup-1"

# ── Platte ───────────────────────────────────────────────────────────────────
ablage="$(docker info -f '{{.DockerRootDir}}' 2>/dev/null)" && [ -d "$ablage" ] || ablage=/
belegt="$(df -P . "$ablage" | awk 'NR > 1 && $5 + 0 > m { m = $5 + 0 } END { print m + 0 }')"
[ "$belegt" -lt "$PLATTE_PROZENT" ] || einmal platte "Schul-Orga: Platte fast voll" "Die Platte des Servers ist zu $belegt % belegt. Ist sie voll, kann die Datenbank nichts mehr speichern.

Was den Platz braucht, zeigt: docker system df
Alten Bau-Abfall räumt ./update.sh weg. Niemals docker volume prune: Dort liegen die Daten."

# ── Veraltetes ───────────────────────────────────────────────────────────────
grenze="$(date -u -d "$ALT_TAGE days ago" +%F 2>/dev/null || date -u -v"-${ALT_TAGE}d" +%F)" # Linux, sonst Mac
vom() { docker image inspect -f '{{.Created}}' "$(docker inspect -f '{{.Image}}' "$1" 2>/dev/null)" 2>/dev/null | cut -c1-10; }
veraltet=""
db="$(vom school-calendar-db)" || db=""
caddy="$(vom caddy)" || caddy="" # heißt er anders, prüft ihn niemand
if [ -n "$db" ] && [[ "$db" < "$grenze" ]]; then
    veraltet+="Postgres vom $db. Erneuern: cd $PWD && ./update.sh"$'\n'
fi
if [ -n "$caddy" ] && [[ "$caddy" < "$grenze" ]]; then
    ordner="$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project.working_dir"}}' caddy)"
    veraltet+="Caddy vom $caddy. Erneuern: cd $ordner && docker compose pull && docker compose up -d"$'\n'
fi
if [ -e "${WURZEL:-}/var/run/reboot-required" ] && awk -v t="$NEUSTART_TAGE" '{ exit $1 < t * 86400 }' "${WURZEL:-}/proc/uptime"; then
    veraltet+="Neue Teile des Betriebssystems warten seit Wochen auf einen Neustart: reboot"$'\n'
fi
[ -z "$veraltet" ] || einmal veraltet "Schul-Orga: Server auffrischen" "Auf dem Server läuft Altes. Darin können bekannte Sicherheitslücken stecken.

$veraltet
Jeder dieser Schritte dauert ein bis zwei Minuten, in denen Schul-Orga nicht erreichbar ist."
