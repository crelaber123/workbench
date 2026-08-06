#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/web"
npm run build
rm -rf "$ROOT/server/static"
mkdir -p "$ROOT/server/static"
cp -R dist/* "$ROOT/server/static/"
echo "Copied web/dist → server/static"
