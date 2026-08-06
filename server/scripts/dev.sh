#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v air >/dev/null 2>&1; then
  echo "air not found, installing github.com/air-verse/air ..."
  go install github.com/air-verse/air@latest
fi

exec air -c .air.toml
