#!/usr/bin/env bash
# Richtet die Git-Hooks ein, einmal je Arbeitsplatz (Vorbild: Bibliothek).
#
# Per core.hooksPath statt durch Kopieren: Git liest die Hooks dann direkt aus
# scripts/git-hooks. Eine Kopie in .git/hooks wäre eine zweite Fassung, die still veraltet.
set -euo pipefail
cd "$(dirname "$0")/.."

git config core.hooksPath scripts/git-hooks
chmod +x scripts/git-hooks/*
echo "✓ core.hooksPath = $(git config --get core.hooksPath)"
for h in scripts/git-hooks/*; do
  echo "  aktiv: $(basename "$h")"
done

# Alte Kopien nur melden: Git liest sie nicht mehr, sie sehen aber aus wie das, was läuft.
ALT="$(find .git/hooks -type f ! -name '*.sample' 2>/dev/null || true)"
if [ -n "$ALT" ]; then
  echo "⚠ In .git/hooks liegen alte Kopien, die Git nicht mehr liest:"
  echo "$ALT"
fi
