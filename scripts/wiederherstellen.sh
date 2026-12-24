#!/usr/bin/env bash
# wiederherstellen.sh – spielt auf dem Server eine Sicherung der Datenbank ein.
#
#   ./scripts/wiederherstellen.sh                                zeigt, welche Sicherungen es gibt
#   ./scripts/wiederherstellen.sh <datei.sql.gz>                 ersetzt die Datenbank durch diese
#   ./scripts/wiederherstellen.sh --ohne-start <datei.sql.gz>    lässt die Anwendung danach stehen
#
# Die Sicherung kommt zuerst in eine zweite Datenbank. Erst wenn sie vollständig ist, tritt sie an die
# Stelle der jetzigen; scheitert etwas, bleibt alles, wie es war. Der jetzige Stand wird vorher
# gesichert. Anhänge liegen in einem eigenen Volume und bleiben unberührt.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

START=ja
if [ "${1:-}" = "--ohne-start" ]; then START=nein; shift; fi

if [ $# -ne 1 ]; then
    echo "Aufruf: $0 [--ohne-start] <datei.sql.gz>. Vorhandene Sicherungen, die neuesten zuerst:"
    find backups -name '*.sql.gz' -type f -exec ls -lt {} + | head -25 | awk '{print "  " $6, $7, $8, " " $9}'
    exit 0
fi
DATEI="$1"

wert() { sed -n "s/^$1=//p" .env.prod | tail -1; }
DB_USER="$(wert DB_USER)"; DB_USER="${DB_USER:-planer_user}"
DB_NAME="$(wert DB_NAME)"; DB_NAME="${DB_NAME:-schulplaner_db}"
NEU="${DB_NAME}_neu"
compose() { docker compose --env-file .env.prod -f docker-compose.prod.yml "$@"; }
sql() { docker exec -i school-calendar-db psql -U "$DB_USER" -v ON_ERROR_STOP=1 -q "$@"; }
ja() { local a; read -r -p "$1 [ja/nein] " a; [ "$a" = ja ]; }

if ! gunzip -c "$DATEI" | tail -5 | grep -q "PostgreSQL database dump complete"; then
    echo "$DATEI ist unvollständig oder keine Sicherung der Datenbank. Es hat sich nichts geändert." >&2
    exit 1
fi
ja "Die Datenbank ${DB_NAME} durch ${DATEI} ersetzen? Was danach dazukam, ist dann weg." || exit 1

ende() {
    local ergebnis=$?
    if [ "$START" = ja ] || [ $ergebnis -ne 0 ]; then compose up -d >/dev/null 2>&1 && echo "Die Anwendung startet wieder."; fi
    if [ $ergebnis -ne 0 ]; then
        sql -d postgres -c "DROP DATABASE IF EXISTS \"$NEU\"" 2>/dev/null || true
        echo "Gescheitert. Die Datenbank ist, wie sie war." >&2
    fi
}
trap ende EXIT
compose stop app pg-backup

VORHER="backups/backup_$(date +%Y%m%d_%H%M%S)_vor_wiederherstellung.sql.gz"
if docker exec school-calendar-db pg_dump -U "$DB_USER" -d "$DB_NAME" | gzip >"$VORHER"; then
    echo "Der jetzige Stand liegt in $VORHER."
else
    rm -f "$VORHER"
    ja "Der jetzige Stand ließ sich nicht sichern. Trotzdem weiter?" || exit 1
fi

sql -d postgres -c "SET client_min_messages = warning" -c "DROP DATABASE IF EXISTS \"$NEU\"" -c "CREATE DATABASE \"$NEU\""
# Die Sicherungen des Dienstes pg-backup bringen das Schema „public“ mit, die von update.sh nicht.
if grep -q '^CREATE SCHEMA public;' <<<"$(gunzip -c "$DATEI" 2>/dev/null | head -200 || true)"; then
    sql -d "$NEU" -c 'DROP SCHEMA public'
fi
# Bis Dezember 2026 schrieb der Dienst mit einem neueren pg_dump eine Zeile, die Postgres 15 nicht kennt.
gunzip -c "$DATEI" | sed '/^SET transaction_timeout = /d' | sql -d "$NEU" --single-transaction >/dev/null

sql -d postgres -c "DROP DATABASE IF EXISTS \"$DB_NAME\" WITH (FORCE)" -c "ALTER DATABASE \"$NEU\" RENAME TO \"$DB_NAME\""
echo "Eingespielt: $DATEI, $(sql -d "$DB_NAME" -At -c 'SELECT COUNT(*) FROM tasks') Anträge, $(sql -d "$DB_NAME" -At -c 'SELECT COUNT(*) FROM users') Lehrkräfte."
