#!/usr/bin/env bash
# Gate gegen unerreichbaren Go-Code (Vorbild: Bibliothek, scripts/deadcode_gate.sh).
#
# golang.org/x/tools/cmd/deadcode rechnet die Erreichbarkeit über den echten Aufrufgraphen ab
# allen main-Paketen (cmd/server, cmd/migrate). Ohne -test: Rot ist auch Code, den nur noch
# Tests aufrufen. Solcher Code sieht grün aus und driftet still vom echten Ablauf weg.
#
# Ausgenommen sind die Testattrappen `mock_*.go`: Sie liegen absichtlich außerhalb von
# *_test.go, weil Tests mehrerer Pakete sie brauchen, und werden nur von Tests erreicht.
#
# Grenze des Werkzeugs: Methoden eines Typs, der irgendwo in ein Interface gewandelt wird,
# gelten alle als erreichbar. So blieb am 09.11.2026 der Speicher der nie eingebauten
# Idempotenz-Middleware unentdeckt, bis die Middleware selbst als tot auffiel.
#
# Reparatur bei Rot: den Code zurückbauen.
# Aufruf: ./scripts/deadcode-gate.sh   (aus jedem Ordner)
set -euo pipefail
cd "$(dirname "$0")/../backend"

# Feste Fassung: `go run` besorgt das Werkzeug selbst, ein fehlendes Werkzeug überspringt die
# Prüfung deshalb nicht. Gerechnet wird für Linux, wie in der CI und auf dem Server.
if ! ALLES="$(go run -exec "env GOOS=linux GOARCH=amd64 CGO_ENABLED=0" golang.org/x/tools/cmd/deadcode@v0.54.0 ./...)"; then
  echo "✗ deadcode konnte nicht laufen."
  exit 1
fi
FUNDE="$(grep -v -E '(^|/)mock_[^/]*\.go:' <<<"$ALLES" || true)"

if [ -n "$FUNDE" ]; then
  echo "✗ Unerreichbarer Code:"
  echo "$FUNDE"
  echo "→ Zurückbauen. Was nur Tests aufrufen, gehört nicht in den ausgelieferten Code."
  exit 1
fi
echo "✓ deadcode: kein unerreichbarer Code."
