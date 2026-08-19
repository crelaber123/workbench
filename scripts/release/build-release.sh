#!/usr/bin/env bash
#
# Build Workbench release packages (binary distribution).
#
# Usage:
#   ./scripts/release/build-release.sh
#   ./scripts/release/build-release.sh [VERSION]
#   ./scripts/release/build-release.sh [VERSION] [GOOS] [GOARCH]
#   ./scripts/release/build-release.sh [VERSION] all
#   PLATFORMS="linux/amd64 darwin/arm64" ./scripts/release/build-release.sh [VERSION]
#
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PKG="${ROOT}/scripts/release/package"
SERVER="${ROOT}/server"
SHELL_DIR="${ROOT}/apps/shell"
cd "$ROOT"

DIST="${ROOT}/dist"

PLATFORM_OPTIONS=(
  "linux/amd64|Linux x86_64 服务器|tar.gz 一键安装包"
  "linux/arm64|Linux ARM64 服务器|tar.gz 一键安装包"
  "darwin/arm64|macOS Apple Silicon|tar.gz 一键安装包（含 shell）"
  "darwin/amd64|macOS Intel|tar.gz 一键安装包（含 shell）"
  "windows/amd64|Windows x86_64|zip 一键安装包（含 shell）"
)

DEFAULT_PLATFORMS=()
HOST_GOOS="$(go env GOOS 2>/dev/null || uname -s | tr '[:upper:]' '[:lower:]')"
HOST_GOARCH="$(go env GOARCH 2>/dev/null || true)"
if [[ -z "$HOST_GOARCH" ]]; then
  case "$(uname -m)" in
    x86_64) HOST_GOARCH=amd64 ;;
    arm64|aarch64) HOST_GOARCH=arm64 ;;
    *) HOST_GOARCH=amd64 ;;
  esac
fi
DEFAULT_PLATFORMS+=("${HOST_GOOS}/${HOST_GOARCH}")
if [[ "${HOST_GOOS}/${HOST_GOARCH}" != "linux/amd64" ]]; then
  DEFAULT_PLATFORMS+=("linux/amd64")
fi

FORCE_INTERACTIVE=false
NON_INTERACTIVE=false

log() { printf '[build] %s\n' "$*"; }
warn() { printf '[build] WARN: %s\n' "$*" >&2; }
die() { printf '[build] ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Workbench 发布包构建脚本

用法:
  ./scripts/release/build-release.sh
  ./scripts/release/build-release.sh 1.0.0
  ./scripts/release/build-release.sh 1.0.0 linux amd64
  ./scripts/release/build-release.sh 1.0.0 all

选项:
  -i, --interactive       强制交互式选择平台
  -y, --non-interactive   跳过交互（无平台参数时用默认）
  -h, --help              显示帮助
EOF
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -i|--interactive) FORCE_INTERACTIVE=true; shift ;;
      -y|--non-interactive) NON_INTERACTIVE=true; shift ;;
      -h|--help) usage; exit 0 ;;
      --) shift; break ;;
      -*) die "unknown option: $1" ;;
      *) break ;;
    esac
  done
  VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}"
  ARG2="${2:-}"
  ARG3="${3:-}"
}

command -v go >/dev/null || die "Go is required"
command -v npm >/dev/null || die "npm is required (build web)"

platform_label() {
  local platform="$1" entry platform_id desc artifact
  for entry in "${PLATFORM_OPTIONS[@]}"; do
    platform_id="${entry%%|*}"
    if [[ "$platform_id" == "$platform" ]]; then
      desc="${entry#*|}"
      desc="${desc%%|*}"
      artifact="${entry##*|}"
      printf '%s — %s (%s)' "$platform_id" "$desc" "$artifact"
      return
    fi
  done
  printf '%s' "$platform"
}

has_explicit_platform_args() {
  [[ -n "${PLATFORMS:-}" ]] && return 0
  [[ -n "$ARG2" ]] && return 0
  return 1
}

should_interact() {
  $NON_INTERACTIVE && return 1
  $FORCE_INTERACTIVE && return 0
  has_explicit_platform_args && return 1
  [[ -t 0 ]]
}

select_platforms_interactive() {
  local -n _out=$1
  local entry platform_id desc artifact
  local -a selected=()
  local input token choice max="${#PLATFORM_OPTIONS[@]}"

  printf '\n'
  log "Workbench 发布构建"
  log "版本: ${VERSION}"
  printf '\n请选择构建平台（支持多选）:\n'
  local i=1
  for entry in "${PLATFORM_OPTIONS[@]}"; do
    platform_id="${entry%%|*}"
    desc="${entry#*|}"
    desc="${desc%%|*}"
    artifact="${entry##*|}"
    printf '  %d) %-14s %s (%s)\n' "$i" "$platform_id" "$desc" "$artifact"
    i=$((i + 1))
  done
  printf '  a) 全选\n'
  printf '  回车) 默认: %s\n' "$(IFS=' + '; echo "${DEFAULT_PLATFORMS[*]}")"
  printf '\n'
  read -r -p '[build] 选择 > ' input || true
  input="$(printf '%s' "$input" | tr ',' ' ')"

  if [[ -z "$input" ]]; then
    _out=("${DEFAULT_PLATFORMS[@]}")
    return
  fi
  if [[ "$input" == "a" || "$input" == "A" ]]; then
    for entry in "${PLATFORM_OPTIONS[@]}"; do
      selected+=("${entry%%|*}")
    done
    _out=("${selected[@]}")
    return
  fi

  for token in $input; do
    [[ "$token" =~ ^[0-9]+$ ]] || die "无效选项: ${token}"
    choice=$((token))
    (( choice >= 1 && choice <= max )) || die "编号超出范围: ${choice}"
    entry="${PLATFORM_OPTIONS[$((choice - 1))]}"
    platform_id="${entry%%|*}"
    local seen=no existing
    for existing in "${selected[@]}"; do
      [[ "$existing" == "$platform_id" ]] && seen=yes && break
    done
    [[ "$seen" != yes ]] && selected+=("$platform_id")
  done
  [[ ${#selected[@]} -gt 0 ]] || die "未选择任何平台"
  _out=("${selected[@]}")
}

resolve_platforms() {
  local -n out="$1"
  if [[ -n "${PLATFORMS:-}" ]]; then
    # shellcheck disable=SC2206
    out=(${PLATFORMS})
    return
  fi
  if [[ "$ARG2" == "all" ]]; then
    for entry in "${PLATFORM_OPTIONS[@]}"; do
      out+=("${entry%%|*}")
    done
    return
  fi
  if [[ -n "$ARG2" ]]; then
    out=("${ARG2}/${ARG3:-amd64}")
    return
  fi
  if should_interact; then
    select_platforms_interactive out
    return
  fi
  out=("${DEFAULT_PLATFORMS[@]}")
}

write_checksum() {
  local archive="$1"
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$archive" > "${archive}.sha256"
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$archive" > "${archive}.sha256"
  fi
}

write_version_file() {
  local path="$1" goos="$2" goarch="$3"
  cat > "$path" <<EOF
version=${VERSION}
goos=${goos}
goarch=${goarch}
built_at=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
EOF
}

build_web() {
  log "Building web UI..."
  "${ROOT}/scripts/build-web.sh"
  [[ -f "${SERVER}/static/index.html" ]] || die "web build missing server/static/index.html"
}

copy_common_assets() {
  local staging="$1"
  local goos="${2:-}"
  mkdir -p "${staging}/sql"

  cp "${PKG}/README.md" "${staging}/README.md"
  cp "${PKG}/config.prod.yaml" "${staging}/config.prod.yaml"
  cp -a "${SERVER}/migrations/." "${staging}/sql/"
  cp -a "${SERVER}/static" "${staging}/static"

  if [[ "$goos" == "windows" ]]; then
    cp "${PKG}/install.ps1" "${staging}/install.ps1"
    cp "${PKG}/uninstall.ps1" "${staging}/uninstall.ps1"
    return
  fi

  mkdir -p "${staging}/systemd" "${staging}/nginx" "${staging}/launchd"
  cp "${PKG}/install.sh" "${staging}/install.sh"
  cp "${PKG}/uninstall.sh" "${staging}/uninstall.sh"
  cp "${PKG}/systemd/workbench.service" "${staging}/systemd/"
  cp "${PKG}/nginx/workbench.conf" "${staging}/nginx/"
  cp "${PKG}/launchd/com.workbench.server.plist" "${staging}/launchd/"
  chmod +x "${staging}/install.sh" "${staging}/uninstall.sh"
}

make_archive() {
  local staging_name="$1"
  local goos="$2"
  local archive
  if [[ "$goos" == "windows" ]]; then
    archive="${DIST}/${staging_name}.zip"
    log "Creating ${archive}"
    if command -v zip >/dev/null 2>&1; then
      (cd "$DIST" && zip -rq "${staging_name}.zip" "$staging_name")
    else
      python3 - "$DIST" "$staging_name" <<'PY'
import sys, zipfile
from pathlib import Path
dist, name = Path(sys.argv[1]), sys.argv[2]
root = dist / name
out = dist / f"{name}.zip"
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
    for p in root.rglob("*"):
        if p.is_file():
            zf.write(p, p.relative_to(dist).as_posix())
PY
    fi
  else
    archive="${DIST}/${staging_name}.tar.gz"
    log "Creating ${archive}"
    tar -czf "$archive" -C "$DIST" "$staging_name"
  fi
  write_checksum "$archive"
  log "Package ready: ${archive}"
}

build_one() {
  local goos="$1"
  local goarch="$2"
  local staging_name="workbench-${VERSION}-${goos}-${goarch}"
  local staging="${DIST}/${staging_name}"
  local server_out="${staging}/bin/workbench-server"
  local shell_out="${staging}/bin/workbench-shell"

  if [[ "$goos" == "windows" ]]; then
    server_out="${staging}/bin/workbench-server.exe"
    shell_out="${staging}/bin/workbench-shell.exe"
  fi

  log "Building workbench ${VERSION} (${goos}/${goarch})"
  rm -rf "$staging"
  mkdir -p "${staging}/bin"

  log "Compiling workbench-server (${goos}/${goarch})..."
  (
    cd "$SERVER"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
      go build -trimpath -ldflags="-s -w" \
      -o "$server_out" .
  )

  if [[ "$goos" == "darwin" ]]; then
    if [[ "$(uname -s)" != "Darwin" ]]; then
      warn "跳过 workbench-shell：只能在 macOS 本机编译 (CGO/WebView)"
    elif [[ "$goarch" != "$HOST_GOARCH" ]]; then
      warn "跳过 workbench-shell：目标 arch ${goarch} 与宿主 ${HOST_GOARCH} 不同，无法可靠交叉编译 CGO"
    else
      log "Compiling workbench-shell (CGO)..."
      (
        cd "$SHELL_DIR"
        CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" \
          -o "$shell_out" .
      )
    fi
  elif [[ "$goos" == "windows" ]]; then
    if [[ "$HOST_GOOS" != "windows" ]]; then
      warn "跳过 workbench-shell：只能在 Windows 本机编译 (CGO/WebView2)"
    elif [[ "$goarch" != "$HOST_GOARCH" ]]; then
      warn "跳过 workbench-shell：目标 arch ${goarch} 与宿主 ${HOST_GOARCH} 不同，无法可靠交叉编译 CGO"
    else
      log "Compiling workbench-shell (CGO)..."
      (
        cd "$SHELL_DIR"
        CGO_ENABLED=1 GOOS=windows GOARCH="$goarch" go build -trimpath -ldflags="-s -w" \
          -o "$shell_out" .
      )
    fi
  fi

  copy_common_assets "$staging" "$goos"
  write_version_file "${staging}/VERSION" "$goos" "$goarch"
  make_archive "$staging_name" "$goos"
}

parse_args "$@"
platforms=()
resolve_platforms platforms
[[ ${#platforms[@]} -gt 0 ]] || die "no build platforms resolved"

log "Selected platform(s):"
for p in "${platforms[@]}"; do
  log "  - $(platform_label "$p")"
done

build_web

log "Cleaning previous builds..."
rm -rf "$DIST"
mkdir -p "$DIST"

built=0
for platform in "${platforms[@]}"; do
  [[ "$platform" == */* ]] || die "invalid platform '${platform}'"
  goos="${platform%%/*}"
  goarch="${platform##*/}"
  build_one "$goos" "$goarch"
  built=$((built + 1))
done

log "Done. Built ${built} package(s) in ${DIST}/"
log "Install: tar xzf dist/workbench-*.tar.gz && cd workbench-* && sudo ./install.sh   # Linux"
log "     or: ./install.sh   # macOS"
log "     or: Expand-Archive …zip; cd …; .\\install.ps1   # Windows"
