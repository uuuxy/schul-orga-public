#!/usr/bin/env bash
# Prüft, ob der Go-Code mit gofmt formatiert ist. Formatierungsrauschen in einem Diff kostet
# bei jedem späteren Review Aufmerksamkeit, die dem Inhalt fehlt.
#
# Das gofmt der Go-Fassung aus backend/go.mod, wie in der CI: Eines im Pfad kann älter sein
# und anders ausrichten.
#
# Aufruf: ./scripts/gofmt-gate.sh   (aus jedem Ordner)
set -euo pipefail
cd "$(dirname "$0")/../backend"

GOFMT="$(go env GOROOT)/bin/gofmt"
UNFORMATIERT="$("$GOFMT" -l .)"
if [ -n "$UNFORMATIERT" ]; then
  echo "✗ Nicht mit gofmt formatiert:"
  echo "$UNFORMATIERT"
  echo "→ Beheben: cd backend && $GOFMT -w <Datei>"
  exit 1
fi
echo "✓ gofmt: alles formatiert."
