#!/usr/bin/env bash
# Example helper to start project-local mysqld (no sudo).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DATA="$ROOT/.data/mysql"
SOCK="$ROOT/.data/mysql.sock"
MYSQLD="${MYSQLD:-/usr/local/mysql/bin/mysqld}"
mkdir -p "$ROOT/.data"
if [ ! -d "$DATA/mysql" ]; then
  "$MYSQLD" --initialize-insecure --user="$(whoami)" --basedir=/usr/local/mysql --datadir="$DATA"
fi
exec "$MYSQLD" \
  --basedir=/usr/local/mysql \
  --datadir="$DATA" \
  --socket="$SOCK" \
  --port=3306 \
  --bind-address=127.0.0.1 \
  --mysqlx=0 \
  --pid-file="$ROOT/.data/mysqld.pid" \
  --log-error="$ROOT/.data/mysqld.err"
