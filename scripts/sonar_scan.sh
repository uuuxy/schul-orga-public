#!/bin/sh
# SonarQube-Analyse inklusive Coverage (Hausmuster aus dem Bibliothek-Projekt).
#
# Warum es dieses Skript gibt: Der Scan läuft von Hand — es gibt keinen Sonar-Job
# in der CI. Ein bloßer `sonar-scanner`-Aufruf lädt KEINE Coverage hoch, und
# SonarQube wertet fehlende Daten nicht als „unbekannt", sondern als 0 %. Die
# Erzeugung der Reports muss deshalb an den Scan gebunden sein.
#
# Achtung: Ohne SONAR_HOST_URL zeigt SonarScanner CLI 8 auf SonarCloud und
# verlangt sonar.organization — der lokale Server muss explizit gesetzt sein
# (hier als Default).
#
# Aufruf:  ./scripts/sonar_scan.sh                          (vom Repo-Root)
#          SONAR_TOKEN=sqp_... ./scripts/sonar_scan.sh      (falls der Server
#          anonyme Analysen nicht mehr erlaubt)
set -eu

export SONAR_HOST_URL="${SONAR_HOST_URL:-http://localhost:9000}"

if ! command -v sonar-scanner >/dev/null 2>&1; then
	echo "sonar-scanner ist nicht installiert — der Scan kann nicht laufen." >&2
	echo "  brew install sonar-scanner" >&2
	exit 1
fi

echo "[1/3] Erzeuge Go-Coverage (backend/coverage.out)."
# Über go-test.sh, damit die Store-Tests gegen Postgres mitzählen.
./scripts/go-test.sh ./... -coverprofile=coverage.out

echo "[2/3] Erzeuge Frontend-Coverage (frontend/coverage/lcov.info)."
(cd frontend && npx vitest run --coverage >/dev/null)

if [ -z "${SONAR_TOKEN:-}" ]; then
	echo "Hinweis: SONAR_TOKEN ist nicht gesetzt. Falls der Server anonyme" >&2
	echo "Analysen nicht erlaubt, bricht der Scan mit 'not authorized' ab —" >&2
	echo "Token unter My Account -> Security erzeugen und übergeben:" >&2
	echo "  SONAR_TOKEN=sqp_... ./scripts/sonar_scan.sh" >&2
fi

echo "[3/3] Starte sonar-scanner gegen ${SONAR_HOST_URL}."
# sonar-scanner liest SONAR_TOKEN selbst aus der Umgebung (nicht als -D übergeben,
# sonst steht das Token in der Prozessliste).
exec sonar-scanner
