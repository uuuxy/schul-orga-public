#!/usr/bin/env bash
# Bekannte Schwachstellen im Go-Code und in der Go-Fassung (Vorbild: Bibliothek).
#
# govulncheck meldet nur, was der Code tatsächlich aufruft. Rot ist also eine Lücke auf einem
# erreichbaren Weg, in einem Modul oder in der Standardbibliothek. Abhilfe ist fast immer eine
# neuere Fassung: `go get <modul>@<fassung>` oder für die Standardbibliothek die Zeile
# `toolchain` in backend/go.mod, dazu das Image im Dockerfile (`golang:<fassung>-alpine`).
#
# Am 09.11.2026 eingeführt, nach zwölf Funden (Go 1.26.6, excelize 2.10.1, x/net 0.54); seitdem
# ohne Fund. Eine Ausnahmeliste gibt es bewusst nicht, solange keine Lücke ohne heile Fassung
# auftritt.
#
# Geprüft wird, was ausgeliefert wird: Linux. Die Fassung v1.1.4 stürzte unter Go 1.27 ab, aber nur
# dort; auf dem Mac blieb das Gate grün.
#
# Aufruf: ./scripts/govulncheck-gate.sh   (aus jedem Ordner)
set -euo pipefail
cd "$(dirname "$0")/../backend"

if ! go run -exec "env GOOS=linux GOARCH=amd64 CGO_ENABLED=0" golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...; then
  echo "✗ govulncheck meldet eine erreichbare Schwachstelle (oder konnte nicht laufen), siehe oben."
  exit 1
fi
echo "✓ govulncheck: keine erreichbare Schwachstelle."
