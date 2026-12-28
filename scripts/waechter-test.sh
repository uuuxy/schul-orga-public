#!/usr/bin/env bash
# waechter-test.sh – prüft waechter.sh mit nachgestelltem Docker, Mailserver und nachgestellter Platte:
# wann er neu startet, wann er schreibt, und dass jede Mail nur einmal kommt. Läuft in Sekunden, vor
# jedem Push und in der CI. Fällt der Wächter aus, merkt es sonst niemand.
set -euo pipefail
cd "$(dirname "$0")/.."
PROBE="$(mktemp -d)"
trap 'rm -rf "$PROBE"' EXIT
export PROBE WURZEL="$PROBE/wurzel"
mkdir -p "$PROBE/bin" "$PROBE/server/backups/last" "$WURZEL/proc" "$WURZEL/var/run"
cp waechter.sh "$PROBE/server/"
FEHLER=0

# ── Attrappen ────────────────────────────────────────────────────────────────
attrappe() { { echo '#!/usr/bin/env bash'; cat; } >"$PROBE/bin/$1" && chmod +x "$PROBE/bin/$1"; }
attrappe timeout <<<'shift; exec "$@"'
attrappe df <<<'printf "Dateisystem Bloecke Benutzt Frei Belegt Ort\n/dev/x 100 1 1 %s%% /\n" "$(cat "$PROBE/belegt")"'
attrappe docker <<'DOCKER'
[ ! -e "$PROBE/docker-aus" ] || exit 1
case "$*" in
"inspect -f {{.State.Status}}"*) cat "$PROBE/zustand-${!#}" ;;
"inspect -f {{.Image}}"*) echo "${!#}" ;;
"inspect -f {{index"*) echo /root/caddy ;;
"image inspect"*) cat "$PROBE/bild-${!#}" ;;
"info "*) echo / ;;
"restart "*) printf '%s ' "$2" >>"$PROBE/neustarts" ;;
esac
DOCKER
attrappe curl <<'CURL'
printf '%s ' "$@" >"$PROBE/argumente"
while [ $# -gt 0 ]; do [ "$1" != --config ] || cat "$2" >"$PROBE/zugang"; shift; done
cat >"$PROBE/mail"
[ ! -e "$PROBE/mailserver-aus" ] || exit 7
sed -n 's/^Subject: =?UTF-8?B?\(.*\)?=$/\1/p' "$PROBE/mail" | base64 -d >>"$PROBE/betreffs"
printf '|' >>"$PROBE/betreffs"
CURL

# ── Ein Server, auf dem alles stimmt ─────────────────────────────────────────
zustand() { echo "$2" >"$PROBE/zustand-school-calendar-$1"; }
sicherung() { # NAME INHALT, schon fertig geschrieben
    rm -f "$PROBE"/server/backups/last/*
    printf '%s\n' "$2" | gzip >"$PROBE/server/backups/last/$1.sql.gz"
    touch -t "$(date -d '1 hour ago' +%Y%m%d%H%M 2>/dev/null || date -v-1H +%Y%m%d%H%M)" "$PROBE/server/backups/last/$1.sql.gz"
}
cat >"$PROBE/server/.env.prod" <<'EINSTELLUNGEN'
SMTP_HOST=mail.schule.test
SMTP_PORT=587
SMTP_USER=schulorga@schule.test
SMTP_PASS='ge"heim\ $1 #x'
SMTP_FROM=Schul-Orga <schulorga@schule.test>
ADMIN_EMAILS=leitung@schule.test, zweite@schule.test
EINSTELLUNGEN
touch -t 202601010000 "$PROBE/server/.env.prod"
zustand db "running healthy"
zustand app "running healthy"
sicherung heute "-- PostgreSQL database dump complete"
echo 40 >"$PROBE/belegt"
heute="$(date -u +%F)T00:00:00Z"
echo "$heute" >"$PROBE/bild-school-calendar-db"
echo "$heute" >"$PROBE/bild-caddy"
echo "9000000.0 1.0" >"$WURZEL/proc/uptime"

# erwarte WAS [BETREFF|…] – ein Lauf des Wächters und die Mails, die dabei hinausgehen
erwarte() {
    : >"$PROBE/betreffs"
    PATH="$PROBE/bin:$PATH" "$PROBE/server/waechter.sh" >"$PROBE/ausgabe" 2>&1 || true
    pruefe "$1" "${2:-}" "$(cat "$PROBE/betreffs")"
}
pruefe() { # WAS SOLL IST
    if [ "$2" = "$3" ]; then echo "  ✓ $1"; else
        echo "  ✗ $1: erwartet „$2“, war „$3“" && sed 's/^/      /' "$PROBE/ausgabe"
        FEHLER=1
    fi
}
neustarts() { cat "$PROBE/neustarts" 2>/dev/null || true; }

# ── Die Fälle ────────────────────────────────────────────────────────────────
erwarte "Alles in Ordnung: keine Mail"

zustand app "running unhealthy"
erwarte "Das Programm hängt, erster Blick: abwarten"
pruefe "  noch kein Neustart" "" "$(neustarts)"
erwarte "Zweiter Blick: noch keine Mail"
pruefe "  Neustart nur für das Programm" "school-calendar-app " "$(neustarts)"
erwarte "Dritter Blick: Mail" "Schul-Orga ist gestört|"
erwarte "Vierter Blick: nicht noch eine"
zustand app "running starting"
erwarte "Es startet gerade: noch kein Urteil"
zustand app "running healthy"
erwarte "Es läuft: Entwarnung" "Schul-Orga läuft wieder|"
erwarte "Danach Ruhe"

rm -f "$PROBE/neustarts"
zustand app "exited"
for i in 1 2; do erwarte "Jemand hat das Programm angehalten, Blick $i"; done
erwarte "Dritter Blick: Mail" "Schul-Orga ist gestört|"
pruefe "  angefasst hat er nichts" "" "$(neustarts)"
zustand app "running healthy"
erwarte "Es läuft wieder" "Schul-Orga läuft wieder|"

touch "$PROBE/docker-aus"
for i in 1 2; do erwarte "Docker antwortet nicht, Blick $i"; done
erwarte "Dritter Blick: Mail" "Schul-Orga ist gestört|"
rm "$PROBE/docker-aus"
erwarte "Docker ist wieder da" "Schul-Orga läuft wieder|"

sicherung heute "CREATE TABLE halb"
erwarte "Die neueste Sicherung ist abgeschnitten" "Schul-Orga: Sicherung fehlt|"
rm "$PROBE"/server/backups/last/*
erwarte "Jetzt fehlt sie ganz: Der Grund ist schon gemeldet"
sicherung heute "-- PostgreSQL database dump complete"
erwarte "Sie ist wieder da: keine Mail"
rm "$PROBE"/server/backups/last/*
touch "$PROBE/server/.env.prod"
erwarte "Gerade erst eingerichtet: Die erste Sicherung darf noch fehlen"
touch -t 202601010000 "$PROBE/server/.env.prod"
touch "$PROBE/mailserver-aus"
erwarte "Sie fehlt, aber der Mailserver ist auch weg"
rm "$PROBE/mailserver-aus"
erwarte "Er ist wieder da: Die Mail wird nachgeholt" "Schul-Orga: Sicherung fehlt|"
sicherung heute "-- PostgreSQL database dump complete"

echo 93 >"$PROBE/belegt"
erwarte "Die Platte ist fast voll" "Schul-Orga: Platte fast voll|"
erwarte "Sie bleibt es: nicht noch eine"
echo 40 >"$PROBE/belegt"

echo "2020-01-16T00:00:00Z" >"$PROBE/bild-caddy"
touch "$WURZEL/var/run/reboot-required"
erwarte "Caddy ist alt, ein Neustart steht aus" "Schul-Orga: Server auffrischen|"
pruefe "  mit dem Befehl für Caddy" 1 "$(grep -c 'cd /root/caddy && docker compose pull' "$PROBE/mail")"
pruefe "  und dem Neustart" 1 "$(grep -c 'reboot$' "$PROBE/mail")"

pruefe "An den Ersten in ADMIN_EMAILS" "To: leitung@schule.test" "$(grep '^To: ' "$PROBE/mail")"
pruefe "Das Passwort kommt mit Sonderzeichen an" 'user = "schulorga@schule.test:ge\"heim\\ $1 #x"' "$(cat "$PROBE/zugang")"
pruefe "und steht nicht in der Liste der Prozesse" 0 "$(grep -c heim "$PROBE/argumente" || true)"

[ "$FEHLER" = 0 ] || { echo "✗ Der Wächter arbeitet nicht, wie er soll." && exit 1; }
echo "✓ Der Wächter meldet, was er soll."
