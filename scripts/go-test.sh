#!/usr/bin/env bash
# Go-Tests wie in der CI, mit einer echten Postgres für die Store-Tests, sobald eine erreichbar
# ist. NewTestStore (backend/internal/store/testdb_test.go) migriert einmal eine Vorlage und
# gibt jedem Test eine eigene Wegwerf-Datenbank daraus. Ohne Postgres werden die Store-Tests
# am Arbeitsplatz übersprungen, in der CI schlagen sie fehl.
#
# Aufruf:  ./scripts/go-test.sh                      (alle Pakete)
#          ./scripts/go-test.sh -race ./internal/... (Argumente gehen an go test)
#
# Datenbank wie scripts/e2e.sh: Vorgabe ist ein lokales Postgres mit dem eigenen Benutzer
# (Homebrew), die CI setzt DB_HOST, DB_PORT, DB_USER und DB_PASSWORD auf ihren Dienst.
set -euo pipefail
cd "$(dirname "$0")/../backend"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-$(whoami)}"
DB_PASSWORD="${DB_PASSWORD:-e2e}"
if [ -z "${TEST_DATABASE_URL:-}" ] && pg_isready -q -h "$DB_HOST" -p "$DB_PORT" 2>/dev/null; then
  export TEST_DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable"
fi
if [ -z "${TEST_DATABASE_URL:-}" ]; then
  echo "Hinweis: Kein Postgres erreichbar, die Store-Tests werden übersprungen."
fi
if [ $# -eq 0 ]; then
  set -- ./...
fi
go test "$@"
