#!/usr/bin/env bash
# End-to-End-Tests gegen einen echten Stand: gebautes Frontend, Backend als Binärdatei und eine
# Wegwerf-Datenbank, die das Skript anlegt und am Ende wieder löscht. Mails gehen an den
# Mock (SMTP_HOST=mock), die Anmeldung nimmt jedes Passwort (DISABLE_AUTH, nur außerhalb der
# Produktion wirksam). So läuft es am Arbeitsplatz und in der CI gleich.
#
# Aufruf:  ./scripts/e2e.sh                    (alle Tests)
#          ./scripts/e2e.sh e2e/antrag.spec.ts  (Argumente gehen an Playwright)
#          E2E_OHNE_BAU=1 ./scripts/e2e.sh      (Frontend nicht neu bauen)
#
# Datenbank: Vorgabe ist ein lokales Postgres mit dem eigenen Benutzer (Homebrew). Die CI setzt
# DB_HOST, DB_PORT, DB_USER und DB_PASSWORD auf ihren Postgres-Dienst.
set -euo pipefail
cd "$(dirname "$0")/.."
WURZEL="$PWD"

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-$(whoami)}"
DB_PASSWORD="${DB_PASSWORD:-e2e}"
DB_NAME="schul_orga_e2e_$$"
# Der erste freie Port ab 8090. Läuft dort schon ein anderes Programm, liefe der Test sonst
# gegen dieses (oder bräche ab, weil das Backend den Port nicht bekommt).
belegt() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
PORT="${E2E_PORT:-8090}"
if [ -z "${E2E_PORT:-}" ]; then
  while belegt "$PORT"; do PORT=$((PORT + 1)); done
fi
ARBEIT="$(mktemp -d)"
SERVER_PID=""
export PGPASSWORD="$DB_PASSWORD"

aufraeumen() {
  if [ -n "$SERVER_PID" ]; then kill "$SERVER_PID" 2>/dev/null || true; wait "$SERVER_PID" 2>/dev/null || true; fi
  dropdb -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" --if-exists "$DB_NAME" || true
  rm -rf "$ARBEIT"
}
trap aufraeumen EXIT

createdb -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" "$DB_NAME"
if [ -z "${E2E_OHNE_BAU:-}" ]; then
  (cd frontend && pnpm build >"$ARBEIT/bau.log" 2>&1) || { cat "$ARBEIT/bau.log"; echo "✗ Frontend-Bau gescheitert."; exit 1; }
fi
(cd backend && go build -o "$ARBEIT/server" ./cmd/server)

# Nur die Variablen, die der Test braucht: Ein DATABASE_URL oder ENV aus der eigenen Shell
# würde sonst still eine andere Datenbank oder die Produktion meinen. Gestartet im Wegwerf-
# Ordner, weil der Server eine .env aus seinem Arbeitsverzeichnis nachlädt (godotenv). Alle
# Seiten kommen von derselben Adresse, deshalb sind die Grenzen je Adresse hochgesetzt.
cd "$ARBEIT"
env -i PATH="$PATH" HOME="$HOME" TZ=Europe/Berlin \
  ENV=development PORT="$PORT" STATIC_DIR="$WURZEL/frontend/dist" UPLOAD_DIR="$ARBEIT/uploads" \
  DB_HOST="$DB_HOST" DB_PORT="$DB_PORT" DB_USER="$DB_USER" DB_PASSWORD="$DB_PASSWORD" DB_NAME="$DB_NAME" \
  DISABLE_AUTH=true ADMIN_EMAILS=admin@schule.test \
  SMTP_HOST=mock SMTP_PORT=587 SMTP_FROM=noreply@schule.test SMTP_USER=e2e SMTP_PASS=e2e \
  LOGIN_RATE_LIMIT=1000 TASK_CREATE_RATE_LIMIT=1000 API_RATE_LIMIT=100000 \
  "$ARBEIT/server" >"$ARBEIT/server.log" 2>&1 &
SERVER_PID=$!
cd "$WURZEL"

if ! curl -sf -o /dev/null --retry 60 --retry-delay 1 --retry-connrefused "http://localhost:$PORT/api/health"; then
  cat "$ARBEIT/server.log"
  echo "✗ Backend ist nicht hochgekommen."
  exit 1
fi

cd frontend
# E2E_DB_URL: Die Tests lesen dort Mails aus der Warteschlange, etwa den Link an eine Stelle,
# wie ihn die Stelle im Postfach fände (e2e/hilfen.ts, linkAusMail).
if ! E2E_BASE_URL="http://localhost:$PORT" E2E_DB_URL="postgresql://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME" \
  pnpm exec playwright test "$@"; then
  echo "── Backend-Log (letzte 40 Zeilen) ──"
  tail -40 "$ARBEIT/server.log"
  exit 1
fi
