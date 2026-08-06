#!/usr/bin/env bash
set -euo pipefail
# Dump workbench DB via TCP (adjust user/pass as needed)
OUT="${1:-workbench-$(date +%Y%m%d-%H%M%S).sql}"
MYSQL_BIN="${MYSQL_BIN:-mysql}"
DUMP_BIN="${DUMP_BIN:-mysqldump}"
if [ -S "${WORKBENCH_MYSQL_SOCK:-}" ]; then
  "$DUMP_BIN" -uworkbench -pworkbench --socket="$WORKBENCH_MYSQL_SOCK" workbench > "$OUT"
else
  "$DUMP_BIN" -uworkbench -pworkbench -h127.0.0.1 -P3306 workbench > "$OUT"
fi
echo "wrote $OUT"
