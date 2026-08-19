#!/usr/bin/env bash
# 启动 Workbench 桌面端（WebView + 本机 API）
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SERVER_DIR="$ROOT/server"
SHELL_DIR="$ROOT/apps/shell"
SERVER_BIN="$SERVER_DIR/tmp/workbench-server"
SHELL_BIN="$SHELL_DIR/workbench-shell"
URL="${WORKBENCH_URL:-http://127.0.0.1:7520}"

mkdir -p "$SERVER_DIR/tmp"

need_build_web=0
if [[ ! -f "$SERVER_DIR/static/index.html" ]]; then
  need_build_web=1
fi
if [[ "${1:-}" == "--rebuild" ]]; then
  need_build_web=1
fi

if [[ "$need_build_web" -eq 1 ]]; then
  echo "==> 构建前端静态资源"
  "$ROOT/scripts/build-web.sh"
fi

echo "==> 编译 server"
(
  cd "$SERVER_DIR"
  go build -o "$SERVER_BIN" .
)

echo "==> 编译桌面壳"
(
  cd "$SHELL_DIR"
  CGO_ENABLED=1 go build -o "$SHELL_BIN" .
)

if ! curl -sf "$URL/health" >/dev/null 2>&1; then
  echo "==> 启动 API: $SERVER_BIN"
  (
    cd "$SERVER_DIR"
    nohup "$SERVER_BIN" >"$ROOT/.data/server.log" 2>&1 &
    echo $! >"$ROOT/.data/server.pid"
  )
  for _ in $(seq 1 40); do
    if curl -sf "$URL/health" >/dev/null 2>&1; then
      break
    fi
    sleep 0.25
  done
  if ! curl -sf "$URL/health" >/dev/null 2>&1; then
    echo "API 未就绪，请检查 MySQL 与 $ROOT/.data/server.log" >&2
    echo "可先执行: nohup $ROOT/scripts/dev-mysql.sh >$ROOT/.data/mysqld.out 2>&1 &" >&2
    exit 1
  fi
else
  echo "==> API 已在运行: $URL"
fi

echo "==> 打开桌面窗口"
export WORKBENCH_URL="$URL"
export WORKBENCH_SERVER_BIN="$SERVER_BIN"
exec "$SHELL_BIN"
