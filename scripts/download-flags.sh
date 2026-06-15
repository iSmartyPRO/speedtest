#!/usr/bin/env bash
# Download all country flag SVGs (3:2) into the frontend public folder.
# Source: https://github.com/catamphetamine/country-flag-icons (MIT)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FRONTEND="$ROOT/src/frontend"
DEST="$FRONTEND/public/icons/flags"
TMP="${TMPDIR:-/tmp}/country-flag-icons-$$"

cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT

echo "→ Installing country-flag-icons (temporary)…"
mkdir -p "$TMP"
npm install --prefix "$TMP" --silent country-flag-icons@1.6.17

SRC="$TMP/node_modules/country-flag-icons/3x2"
if [[ ! -d "$SRC" ]]; then
  echo "Error: package not found at $SRC" >&2
  exit 1
fi

mkdir -p "$DEST"
cp "$SRC"/*.svg "$DEST/"

COUNT=$(find "$DEST" -maxdepth 1 -name '*.svg' | wc -l)
echo "→ Copied $COUNT SVG flags to $DEST"

echo "→ Regenerating TypeScript manifest…"
cd "$FRONTEND" && node scripts/copy-flags.js

echo "Done. Flags available at /icons/flags/{code}.svg"
