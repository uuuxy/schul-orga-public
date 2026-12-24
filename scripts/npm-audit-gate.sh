#!/usr/bin/env bash
# pnpm audit über das ausgelieferte Frontend (Vorbild: Bibliothek, scripts/npm-audit-gate.sh).
#
# Rot ist eine Lücke HIGH oder CRITICAL in einer Abhängigkeit, die im Browser landet
# (--prod --audit-level=high). Pakete, die nur Bau und Tests brauchen, blockieren nicht.
#
# Ein Ausfall der Registry ist kein Befund: Der Audit-Endpunkt ist manchmal kurz weg. Deshalb
# VERSUCHE Anläufe (Vorgabe 1, die CI nimmt 3) im Abstand von 20 Sekunden, danach Exit 2.
#
# Aufruf: ./scripts/npm-audit-gate.sh   (aus jedem Ordner)
# Exit:   0 kein Befund · 1 Befund HIGH oder CRITICAL · 2 Audit-Endpunkt nicht erreichbar
set -uo pipefail
cd "$(dirname "$0")/../frontend" || exit 1

versuche="${VERSUCHE:-1}"
for ((versuch = 1; versuch <= versuche; versuch++)); do
  if ausgabe=$(pnpm audit --prod --audit-level=high 2>&1); then
    echo "$ausgabe" | tail -3
    echo "✓ pnpm audit: keine hohe oder kritische Lücke im ausgelieferten Frontend."
    exit 0
  fi
  echo "$ausgabe"
  if ! grep -qiE "Service Unavailable|ENOTFOUND|ETIMEDOUT|ECONNRESET|ERR_PNPM_AUDIT_BAD_RESPONSE" <<<"$ausgabe"; then
    echo "✗ pnpm audit meldet eine hohe oder kritische Lücke, siehe oben."
    exit 1
  fi
  if ((versuch < versuche)); then
    echo "Versuch $versuch: Audit-Endpunkt nicht erreichbar, neuer Versuch in 20 s …"
    sleep 20
  fi
done
exit 2
