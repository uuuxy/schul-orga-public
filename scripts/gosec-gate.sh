#!/usr/bin/env bash
# Statische Sicherheitsanalyse mit gosec, als Ratsche (Vorbild: Bibliothek, scripts/gosec-gate.sh).
#
# Die Bibliothek hat keinen offenen Fund mehr. Hier standen am 09.11.2026 noch 49 Funde; sie
# stehen je Regel und Datei gezählt in scripts/gosec-bestand.txt. Rot wird der Lauf bei jedem
# Fund, der nicht im Bestand steht, und bei einer Zahl im Bestand, die höher ist als nötig
# (dann den Bestand senken). Zeilennummern zählen nicht, sie verschieben sich bei jeder Änderung.
#
# Aufruf: ./scripts/gosec-gate.sh   (aus jedem Ordner)
set -euo pipefail
cd "$(dirname "$0")/../backend"

# Feste Fassung: Ein neues gosec bringt neue Regeln mit, die sich mit einem eigenen Commit
# melden sollen. `go run` besorgt das Werkzeug selbst. Gerechnet wird für Linux, wie in der CI und
# auf dem Server.
GOSEC_FASSUNG="v2.31.0"
BESTAND="../scripts/gosec-bestand.txt"

FUNDE="$(mktemp)"
LOG="$(mktemp)"
trap 'rm -f "$FUNDE" "$LOG"' EXIT

if ! go run -exec "env GOOS=linux GOARCH=amd64 CGO_ENABLED=0" "github.com/securego/gosec/v2/cmd/gosec@${GOSEC_FASSUNG}" \
  -no-fail -fmt=golint -out="$FUNDE" ./... >"$LOG" 2>&1; then
  cat "$LOG"
  echo "✗ gosec konnte nicht laufen."
  exit 1
fi

# Ein Lauf, der keine Datei geprüft hat, ist kein Ergebnis.
DATEIEN="$(grep -c 'Checking file' "$LOG" || true)"
if [ "$DATEIEN" -eq 0 ]; then
  cat "$LOG"
  echo "✗ gosec hat keine Datei geprüft."
  exit 1
fi

# Typfehler heißen: gosec versteht diese Go-Fassung nicht und prüft still nichts (so v2.29.0
# unter Go 1.27). Dann zeigt der Bestand „senken“, obwohl nichts behoben ist.
if grep -q 'has type errors' "$LOG"; then
  grep -m 3 'has type errors' "$LOG"
  echo "✗ gosec kann den Code nicht lesen (Typfehler). gosec anheben (GOSEC_FASSUNG)."
  exit 1
fi
# "/pfad/backend/datei.go:12:3: [CWE-…] Text (Rule:G104, …)" → "G104 datei.go", dann gezählt.
IST="$(sed -E "s|^$PWD/([^:]+):[0-9]+:[0-9]+: .*\(Rule:(G[0-9]+),.*|\2 \1|" "$FUNDE" | sort | uniq -c)"
SOLL="$(grep -v -E '^(#|$)' "$BESTAND")"

ABWEICHUNG="$(awk '
  FNR == NR { soll[$2 " " $3] = $1; next }
  { ist[$2 " " $3] = $1 }
  END {
    for (k in ist) if (ist[k] > soll[k] + 0) printf "  neu:    %s (%d statt %d)\n", k, ist[k], soll[k] + 0
    for (k in soll) if (ist[k] + 0 < soll[k]) printf "  senken: %s auf %d (Bestand %d)\n", k, ist[k] + 0, soll[k]
  }' <(echo "$SOLL") <(echo "$IST") | sort)"

if [ -n "$ABWEICHUNG" ]; then
  echo "✗ gosec weicht vom Bestand ab:"
  echo "$ABWEICHUNG"
  echo "→ „neu“: den Fund beheben, die Stelle zeigt in backend/:"
  echo "    go run github.com/securego/gosec/v2/cmd/gosec@${GOSEC_FASSUNG} ./..."
  echo "  „senken“: die Zahl in scripts/gosec-bestand.txt verringern oder die Zeile löschen."
  exit 1
fi
ANZAHL="$(echo "$IST" | awk '{ s += $1 } END { print s + 0 }')"
echo "✓ gosec: ${DATEIEN} Dateien geprüft, ${ANZAHL} Funde, alle im Bestand."
