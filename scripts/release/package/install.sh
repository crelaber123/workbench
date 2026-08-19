#!/usr/bin/env bash
#
# Workbench — 一键安装脚本（二进制 / 源码；Linux systemd 或 macOS launchd）
#
set -euo pipefail

OS_NAME="$(uname -s)"
TOTAL_STEPS=10

SOURCE_MODE=false
SKIP_BUILD_DEPS=false
PACKAGE_MODE=""
readonly GO_MIN_VERSION="1.22"
readonly GO_DOWNLOAD_VERSION="1.25.0"
readonly NODE_MIN_MAJOR="18"

PACKAGE=""
PACKAGE_URL=""
DOMAIN=""
HTTP_PORT="80"
SKIP_DEPS=false
SKIP_WEB=false
UNINSTALL=false

MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-}"
MYSQL_USER="${MYSQL_USER:-workbench}"
MYSQL_PASSWORD="${MYSQL_PASSWORD:-}"
MYSQL_DATABASE="${MYSQL_DATABASE:-workbench}"
MYSQL_HOST="${MYSQL_HOST:-127.0.0.1}"
MYSQL_PORT="${MYSQL_PORT:-3306}"

STEP=0
INSTALL_PREFIX=""
CONFIG_DIR=""
LOG_DIR=""
SERVICE="workbench"
LAUNCHD_LABEL="com.workbench.server"
IS_DARWIN=false
IS_LINUX=false

step_begin() {
  STEP=$((STEP + 1))
  printf '\n\033[1;36m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\033[0m\n'
  printf '\033[1;36m[步骤 %d/%d] %s\033[0m\n' "$STEP" "$TOTAL_STEPS" "$1"
  printf '\033[1;36m━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\033[0m\n'
}

log()     { printf '  \033[1;32m✔ %s\033[0m\n' "$*"; }
detail()  { printf '  \033[0;37m· %s\033[0m\n' "$*"; }
progress(){ printf '  \033[0;36m→ %s\033[0m\n' "$*"; }
warn()    { printf '  \033[1;33m⚠ %s\033[0m\n' "$*"; }
err()     { printf '  \033[1;31m✘ %s\033[0m\n' "$*" >&2; }
die()     { err "$*"; exit 1; }

usage() {
  cat <<'EOF'
Workbench 一键安装脚本

用法:
  sudo ./install.sh                          # Linux：在解压后的发布包目录内执行
  ./install.sh                               # macOS：用户态安装（无需 root）
  ./install.sh --from-source                 # 源码编译后安装
  ./install.sh --package /path/to.tar.gz
  curl -fsSL URL/install.sh | bash -s -- --package-url URL

选项:
  --from-source           源码编译安装
  --skip-build-deps       跳过 Go/Node 安装（需本机已就绪）
  --package PATH          本地发布包 (.tar.gz)
  --package-url URL       从 URL 下载发布包
  --domain DOMAIN         对外访问地址（如 https://wb.example.com）
  --http-port PORT        Nginx 监听端口（仅 Linux），默认 80
  --mysql-user USER       MySQL 业务用户，默认 workbench
  --mysql-password PASS   MySQL 业务密码（默认随机生成）
  --mysql-database NAME   库名，默认 workbench
  --mysql-host HOST       默认 127.0.0.1
  --mysql-port PORT       默认 3306
  --mysql-root-password P MySQL root 密码（Linux 新建实例可能为空）
  --skip-deps             跳过 MySQL / Nginx / Homebrew 依赖安装
  --skip-web              仅 API：Linux 不装 Nginx，监听 0.0.0.0:7520
  --uninstall             执行卸载
  -h, --help              显示帮助
EOF
  exit "${1:-0}"
}

rand_hex() {
  local n="${1:-32}"
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$n"
  else
    head -c "$((n / 2))" /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --package)              PACKAGE="$2"; shift 2 ;;
      --package-url)          PACKAGE_URL="$2"; shift 2 ;;
      --domain)               DOMAIN="$2"; shift 2 ;;
      --http-port)            HTTP_PORT="$2"; shift 2 ;;
      --mysql-user)           MYSQL_USER="$2"; shift 2 ;;
      --mysql-password)       MYSQL_PASSWORD="$2"; shift 2 ;;
      --mysql-database)       MYSQL_DATABASE="$2"; shift 2 ;;
      --mysql-host)           MYSQL_HOST="$2"; shift 2 ;;
      --mysql-port)           MYSQL_PORT="$2"; shift 2 ;;
      --mysql-root-password)  MYSQL_ROOT_PASSWORD="$2"; shift 2 ;;
      --skip-deps)            SKIP_DEPS=true; shift ;;
      --skip-web)             SKIP_WEB=true; shift ;;
      --from-source)          SOURCE_MODE=true; shift ;;
      --skip-build-deps)      SKIP_BUILD_DEPS=true; shift ;;
      --uninstall)            UNINSTALL=true; shift ;;
      -h|--help)              usage 0 ;;
      *)                      die "未知参数: $1（使用 --help 查看帮助）" ;;
    esac
  done

  if $SOURCE_MODE; then
    PACKAGE_MODE="source"
    TOTAL_STEPS=11
  fi
}

init_paths() {
  case "$OS_NAME" in
    Darwin)
      IS_DARWIN=true
      INSTALL_PREFIX="${HOME}/.local/opt/workbench"
      CONFIG_DIR="${HOME}/.workbench"
      LOG_DIR="${HOME}/Library/Logs/Workbench"
      ;;
    Linux)
      IS_LINUX=true
      INSTALL_PREFIX="/opt/workbench"
      CONFIG_DIR="/etc/workbench"
      LOG_DIR="/var/log/workbench"
      ;;
    *)
      die "不支持的操作系统: ${OS_NAME}（仅 Linux / macOS）"
      ;;
  esac
}

require_root_linux() {
  if $IS_LINUX; then
    progress "检查 root 权限..."
    [[ "${EUID:-$(id -u)}" -eq 0 ]] || die "Linux 请使用 root 权限运行: sudo $0"
    log "root 权限验证通过"
  else
    detail "macOS 用户态安装，当前用户: $(id -un)"
  fi
}

require_platform() {
  progress "检查操作系统..."
  if $IS_LINUX; then
    command -v systemctl >/dev/null 2>&1 || die "未检测到 systemd，无法安装服务"
    log "操作系统: Linux $(uname -m)，systemd 可用"
  else
    log "操作系统: macOS $(uname -m)"
  fi
}

detect_os_linux() {
  PKG_MGR=""
  if ! $IS_LINUX; then
    return
  fi
  progress "识别 Linux 发行版与包管理器..."
  if [[ -f /etc/os-release ]]; then
    # shellcheck source=/dev/null
    . /etc/os-release
    OS_PRETTY="${PRETTY_NAME:-${ID:-unknown}}"
  else
    OS_PRETTY="unknown"
  fi
  if command -v apt-get >/dev/null 2>&1; then
    PKG_MGR="apt"
  elif command -v dnf >/dev/null 2>&1; then
    PKG_MGR="dnf"
  elif command -v yum >/dev/null 2>&1; then
    PKG_MGR="yum"
  else
    die "不支持的包管理器（需要 apt、dnf 或 yum）"
  fi
  log "发行版: ${OS_PRETTY}"
  log "包管理器: ${PKG_MGR}"
}

print_install_plan() {
  printf '\n\033[1;35m╔══════════════════════════════════════════════════╗\033[0m\n'
  printf '\033[1;35m║         Workbench 一键安装程序                   ║\033[0m\n'
  printf '\033[1;35m╚══════════════════════════════════════════════════╝\033[0m\n'
  detail "安装目录: ${INSTALL_PREFIX}"
  detail "配置目录: ${CONFIG_DIR}"
  detail "日志目录: ${LOG_DIR}"
  detail "MySQL: ${MYSQL_USER}@${MYSQL_HOST}:${MYSQL_PORT}/${MYSQL_DATABASE}"
  if $IS_LINUX; then
    detail "HTTP 端口: ${HTTP_PORT}"
  fi
  detail "访问地址: ${DOMAIN:-（安装时自动检测）}"
  $SKIP_DEPS && detail "模式: 跳过依赖安装 (--skip-deps)"
  $SKIP_WEB && detail "模式: 仅 API (--skip-web)"
  if [[ "$PACKAGE_MODE" == "source" ]] || $SOURCE_MODE; then
    detail "安装模式: 源码编译 (--from-source)"
  fi
  printf '\n'
}

server_ip() {
  local ip=""
  if $IS_DARWIN; then
    ip=$(ipconfig getifaddr en0 2>/dev/null || true)
    [[ -n "$ip" ]] || ip=$(ipconfig getifaddr en1 2>/dev/null || true)
  else
    ip=$(hostname -I 2>/dev/null | awk '{print $1}')
  fi
  [[ -n "$ip" ]] || ip="127.0.0.1"
  printf '%s' "$ip"
}

resolve_domain() {
  if [[ -z "$DOMAIN" ]]; then
    if $IS_DARWIN || $SKIP_WEB; then
      DOMAIN="http://127.0.0.1:7520"
    else
      DOMAIN="http://$(server_ip)"
      if [[ "$HTTP_PORT" != "80" ]]; then
        DOMAIN="${DOMAIN}:${HTTP_PORT}"
      fi
    fi
    detail "未指定 --domain，使用: ${DOMAIN}"
  else
    detail "使用指定域名: ${DOMAIN}"
  fi
}

ensure_brew() {
  if command -v brew >/dev/null 2>&1; then
    log "Homebrew 已安装"
    return
  fi
  die "未找到 Homebrew。请先安装: https://brew.sh 后重试"
}

install_system_deps() {
  step_begin "安装系统依赖（MySQL / Nginx）"

  if $SKIP_DEPS; then
    warn "已跳过系统依赖安装 (--skip-deps)"
    detail "请确保 MySQL 已就绪且可连接"
    return
  fi

  if $IS_DARWIN; then
    ensure_brew
    progress "通过 Homebrew 安装 mysql..."
    if brew list mysql >/dev/null 2>&1 || brew list mysql@8.0 >/dev/null 2>&1; then
      log "MySQL 已通过 Homebrew 安装"
    else
      brew install mysql
      log "MySQL 安装完成"
    fi
    progress "启动 MySQL 服务..."
    brew services start mysql 2>/dev/null || brew services start mysql@8.0 2>/dev/null || true
    sleep 2
    log "MySQL 服务已请求启动"
    return
  fi

  progress "将通过 ${PKG_MGR} 安装 MySQL 与相关工具..."
  case "$PKG_MGR" in
    apt)
      export DEBIAN_FRONTEND=noninteractive
      apt-get update -qq
      local pkgs=(mysql-server curl ca-certificates)
      if ! $SKIP_WEB; then
        pkgs+=(nginx)
      fi
      apt-get install -y -qq "${pkgs[@]}" >/dev/null
      ;;
    dnf|yum)
      local pkgs=(mysql-server curl ca-certificates)
      if ! $SKIP_WEB; then
        pkgs+=(nginx)
      fi
      $PKG_MGR install -y "${pkgs[@]}" >/dev/null 2>&1 || \
        $PKG_MGR install -y mariadb-server curl ca-certificates nginx >/dev/null 2>&1 || true
      ;;
  esac
  log "系统依赖软件包安装完成"

  progress "设置 MySQL 开机自启并启动..."
  systemctl enable --now mysql mysqld mariadb 2>/dev/null || true
  log "MySQL 服务已启动"

  if ! $SKIP_WEB; then
    progress "设置 Nginx 开机自启并启动..."
    systemctl enable --now nginx 2>/dev/null || true
    log "Nginx 服务已启动"
  fi
}

ensure_user_linux() {
  if ! $IS_LINUX; then
    return
  fi
  step_begin "创建系统用户与目录"

  if id workbench &>/dev/null; then
    log "系统用户 workbench 已存在"
  else
    progress "创建系统用户 workbench..."
    useradd --system --home-dir "$INSTALL_PREFIX" --shell /usr/sbin/nologin workbench
    log "用户 workbench 创建成功"
  fi

  mkdir -p "$INSTALL_PREFIX" "$CONFIG_DIR" "$LOG_DIR"
  chmod 750 "$CONFIG_DIR"
  chown -R workbench:workbench "$LOG_DIR"
  log "目录就绪"
}

ensure_dirs_darwin() {
  if ! $IS_DARWIN; then
    return
  fi
  step_begin "创建安装目录"
  mkdir -p "$INSTALL_PREFIX" "$CONFIG_DIR" "$LOG_DIR" "${INSTALL_PREFIX}/bin"
  log "目录就绪"
}

find_package_root() {
  local script_dir dir
  script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  dir="$script_dir"
  while true; do
    if is_binary_package "$dir" || is_source_package "$dir"; then
      printf '%s' "$dir"
      return
    fi
    [[ "$dir" == "/" ]] && break
    dir="$(cd "${dir}/.." && pwd)"
  done
  return 1
}

go_version_ok() {
  command -v go >/dev/null 2>&1 || return 1
  local ver major minor
  ver="$(go env GOVERSION 2>/dev/null | sed 's/^go//')"
  major="${ver%%.*}"
  minor="$(echo "$ver" | cut -d. -f2)"
  [[ -n "$major" && -n "$minor" ]] || return 1
  (( major > ${GO_MIN_VERSION%%.*} )) && return 0
  (( major == ${GO_MIN_VERSION%%.*} && minor >= ${GO_MIN_VERSION#*.} )) && return 0
  return 1
}

node_version_ok() {
  command -v node >/dev/null 2>&1 || return 1
  local major
  major="$(node -p "process.versions.node.split('.')[0]" 2>/dev/null || true)"
  [[ -n "$major" ]] || return 1
  (( major >= NODE_MIN_MAJOR ))
}

go_hw_arch() {
  case "$(uname -m)" in
    x86_64) printf '%s' "amd64" ;;
    aarch64|arm64) printf '%s' "arm64" ;;
    *) die "不支持的 CPU 架构: $(uname -m)" ;;
  esac
}

install_go_toolchain() {
  local arch tarball url os
  arch="$(go_hw_arch)"
  if $IS_DARWIN; then
    os="darwin"
  else
    os="linux"
  fi
  tarball="go${GO_DOWNLOAD_VERSION}.${os}-${arch}.tar.gz"
  url="https://go.dev/dl/${tarball}"

  progress "安装 Go ${GO_DOWNLOAD_VERSION} (${os}/${arch})..."
  curl -fsSL "$url" -o "/tmp/${tarball}"
  if $IS_DARWIN; then
    local dest="${HOME}/.local/go"
    rm -rf "$dest"
    mkdir -p "${HOME}/.local"
    tar -C "${HOME}/.local" -xzf "/tmp/${tarball}"
    export PATH="${dest}/bin:${PATH}"
  else
    rm -rf /usr/local/go
    tar -C /usr/local -xzf "/tmp/${tarball}"
    ln -sf /usr/local/go/bin/go /usr/local/bin/go
    ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
    export PATH="/usr/local/go/bin:${PATH}"
  fi
  rm -f "/tmp/${tarball}"
  go_version_ok || die "Go 安装后版本仍不满足 >= ${GO_MIN_VERSION}"
  log "Go 工具链安装完成: $(go env GOVERSION)"
}

install_node_toolchain() {
  if $IS_DARWIN; then
    ensure_brew
    if node_version_ok; then
      log "Node 已安装: $(node -v)"
      return
    fi
    progress "通过 Homebrew 安装 node..."
    brew install node
    node_version_ok || die "Node 版本过低（需要 >= ${NODE_MIN_MAJOR}）"
    log "Node 安装完成: $(node -v)"
    return
  fi

  if node_version_ok; then
    log "Node 已安装: $(node -v)"
    return
  fi
  progress "安装 Node.js (NodeSource ${NODE_MIN_MAJOR}.x)..."
  case "$PKG_MGR" in
    apt)
      curl -fsSL "https://deb.nodesource.com/setup_${NODE_MIN_MAJOR}.x" | bash -
      apt-get install -y -qq nodejs >/dev/null
      ;;
    dnf|yum)
      curl -fsSL "https://rpm.nodesource.com/setup_${NODE_MIN_MAJOR}.x" | bash -
      $PKG_MGR install -y nodejs >/dev/null
      ;;
  esac
  node_version_ok || die "Node 安装失败或不满足 >= ${NODE_MIN_MAJOR}"
  log "Node 安装完成: $(node -v)"
}

install_build_deps() {
  step_begin "安装编译依赖（Go / Node）"

  if [[ "$PACKAGE_MODE" != "source" ]]; then
    warn "非源码模式，跳过编译依赖安装"
    return
  fi

  if $SKIP_BUILD_DEPS; then
    warn "已跳过编译依赖安装 (--skip-build-deps)"
    go_version_ok || die "需要 Go >= ${GO_MIN_VERSION}"
    node_version_ok || die "需要 Node >= ${NODE_MIN_MAJOR}"
    log "编译工具链检查通过"
    return
  fi

  if go_version_ok; then
    log "Go 已安装: $(go env GOVERSION)"
  else
    install_go_toolchain
  fi
  install_node_toolchain
}

is_source_package() {
  [[ -f "$1/server/go.mod" && -f "$1/server/main.go" ]]
}

is_binary_package() {
  [[ -f "$1/bin/workbench-server" || -f "$1/bin/workbench-server.exe" ]]
}

resolve_package_mode() {
  local root="$1"
  if $SOURCE_MODE; then
    is_source_package "$root" || die "源码模式需要 server/go.mod 与 server/main.go"
    PACKAGE_MODE="source"
    return
  fi
  if is_binary_package "$root"; then
    PACKAGE_MODE="binary"
    return
  fi
  if is_source_package "$root"; then
    PACKAGE_MODE="source"
    SOURCE_MODE=true
    TOTAL_STEPS=11
    detail "检测到源码包，自动切换为源码编译模式"
    return
  fi
  die "无法识别发布包类型（需要 bin/workbench-server 或 server/go.mod）"
}

copy_package_assets() {
  local src_dir="$1"

  for d in systemd nginx launchd sql; do
    if [[ -d "${src_dir}/${d}" ]]; then
      progress "复制 ${d}/ ..."
      mkdir -p "${INSTALL_PREFIX}/${d}"
      cp -a "${src_dir}/${d}/." "${INSTALL_PREFIX}/${d}/"
      log "${d}/ 复制完成"
    fi
  done

  if [[ -f "${src_dir}/config.prod.yaml" ]]; then
    cp "${src_dir}/config.prod.yaml" "$INSTALL_PREFIX/"
  fi

  if [[ -f "${src_dir}/uninstall.sh" ]]; then
    cp "${src_dir}/uninstall.sh" "$INSTALL_PREFIX/"
    chmod +x "${INSTALL_PREFIX}/uninstall.sh"
  fi

  if [[ -d "${src_dir}/static" ]]; then
    progress "复制 Web 静态资源..."
    rm -rf "${INSTALL_PREFIX}/static"
    cp -a "${src_dir}/static" "$INSTALL_PREFIX/"
    log "static/ 复制完成"
  fi
}

build_web_into_prefix() {
  progress "构建前端并复制到 static/ ..."
  (
    cd "${INSTALL_PREFIX}/web"
    npm ci --prefer-offline 2>/dev/null || npm install
    npm run build
  )
  rm -rf "${INSTALL_PREFIX}/static"
  mkdir -p "${INSTALL_PREFIX}/static"
  cp -R "${INSTALL_PREFIX}/web/dist/." "${INSTALL_PREFIX}/static/"
  log "前端构建完成"
}

compile_from_source() {
  step_begin "编译 Workbench"

  build_web_into_prefix

  progress "编译后端..."
  mkdir -p "${INSTALL_PREFIX}/bin"
  (
    cd "${INSTALL_PREFIX}/server"
    export PATH="${HOME}/.local/go/bin:/usr/local/go/bin:${PATH}"
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "${INSTALL_PREFIX}/bin/workbench-server" .
  )
  [[ -x "${INSTALL_PREFIX}/bin/workbench-server" ]] || die "后端编译失败"
  chmod 755 "${INSTALL_PREFIX}/bin/workbench-server"
  log "后端编译完成"

  if $IS_DARWIN; then
    progress "编译桌面壳 (CGO)..."
    (
      cd "${INSTALL_PREFIX}/apps/shell"
      export PATH="${HOME}/.local/go/bin:/usr/local/go/bin:${PATH}"
      CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "${INSTALL_PREFIX}/bin/workbench-shell" .
    )
    [[ -x "${INSTALL_PREFIX}/bin/workbench-shell" ]] || die "桌面壳编译失败"
    chmod 755 "${INSTALL_PREFIX}/bin/workbench-shell"
    log "桌面壳编译完成"
  fi
}

deploy_source_package() {
  local src_dir="$1"
  command -v rsync >/dev/null 2>&1 || die "源码安装需要 rsync"

  progress "部署源码到 ${INSTALL_PREFIX} ..."
  mkdir -p "$INSTALL_PREFIX"
  rsync -a \
    --exclude dist \
    --exclude .git \
    --exclude .cursor \
    --exclude .codegraph \
    --exclude .idea \
    --exclude web/node_modules \
    --exclude web/dist \
    --exclude server/tmp \
    --exclude server/static \
    --exclude .data \
    "${src_dir}/" "${INSTALL_PREFIX}/"
  log "源码部署完成"

  # 发布模板可能在 package/ 或根目录
  if [[ -d "${src_dir}/scripts/release/package" ]]; then
    copy_package_assets "${src_dir}/scripts/release/package"
    if [[ -d "${src_dir}/server/migrations" ]]; then
      mkdir -p "${INSTALL_PREFIX}/sql"
      cp -a "${src_dir}/server/migrations/." "${INSTALL_PREFIX}/sql/"
    fi
  else
    copy_package_assets "$src_dir"
  fi

  compile_from_source
}

extract_package() {
  step_begin "部署应用程序文件"
  local src_dir tmp

  if [[ -n "$PACKAGE_URL" ]]; then
    progress "从远程 URL 下载发布包..."
    tmp="$(mktemp -d)"
    curl -fsSL "$PACKAGE_URL" -o "${tmp}/package.tar.gz"
    PACKAGE="${tmp}/package.tar.gz"
    log "发布包下载完成"
  fi

  if [[ -n "$PACKAGE" ]]; then
    [[ -f "$PACKAGE" ]] || die "发布包不存在: $PACKAGE"
    progress "解压发布包..."
    tmp="$(mktemp -d)"
    tar -xzf "$PACKAGE" -C "$tmp"
    src_dir="$(find "$tmp" -mindepth 1 -maxdepth 1 -type d | head -1)"
    [[ -n "$src_dir" ]] || die "发布包格式无效（缺少顶层目录）"
    log "发布包解压完成"
  else
    progress "使用当前目录作为发布包来源..."
    src_dir="$(find_package_root)" || die "请在发布包解压目录内运行，或使用 --package 指定 tar.gz"
    detail "来源目录: ${src_dir}"
  fi

  resolve_package_mode "$src_dir"

  if [[ "$PACKAGE_MODE" == "source" ]]; then
    install_build_deps
    deploy_source_package "$src_dir"
    if $IS_LINUX; then
      chown -R workbench:workbench "$INSTALL_PREFIX"
    fi
    log "源码部署与编译全部完成"
    return
  fi

  [[ -f "${src_dir}/bin/workbench-server" ]] || die "发布包缺少 bin/workbench-server"

  progress "清理旧版安装文件..."
  mkdir -p "$INSTALL_PREFIX"
  # 保留目录本身，清理内容
  find "$INSTALL_PREFIX" -mindepth 1 -maxdepth 1 -exec rm -rf {} +
  log "旧文件已清理"

  progress "复制后端二进制..."
  mkdir -p "${INSTALL_PREFIX}/bin"
  cp -a "${src_dir}/bin/." "${INSTALL_PREFIX}/bin/"
  chmod 755 "${INSTALL_PREFIX}/bin/workbench-server"
  if [[ -f "${INSTALL_PREFIX}/bin/workbench-shell" ]]; then
    chmod 755 "${INSTALL_PREFIX}/bin/workbench-shell"
  fi
  log "二进制部署完成"

  copy_package_assets "$src_dir"

  if $IS_LINUX; then
    chown -R workbench:workbench "$INSTALL_PREFIX"
  fi
  log "应用程序文件部署全部完成"
}

mysql_cli() {
  local args=(-h "$MYSQL_HOST" -P "$MYSQL_PORT")
  if [[ -n "$MYSQL_ROOT_PASSWORD" ]]; then
    args+=(-uroot -p"${MYSQL_ROOT_PASSWORD}")
  else
    args+=(-uroot)
  fi
  mysql "${args[@]}" "$@"
}

mysql_cli_app() {
  mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"${MYSQL_PASSWORD}" "$@"
}

setup_mysql() {
  step_begin "初始化 MySQL 库与迁移"

  if [[ -z "$MYSQL_PASSWORD" ]]; then
    MYSQL_PASSWORD="$(rand_hex 12)"
    detail "已生成 MySQL 业务用户密码"
  fi

  progress "等待 MySQL 可连接..."
  local i=0
  until mysql_cli -e "SELECT 1" >/dev/null 2>&1; do
    i=$((i + 1))
    if (( i > 30 )); then
      die "无法以 root 连接 MySQL。可设置 --mysql-root-password 或 --skip-deps 后自行建库"
    fi
    sleep 2
  done
  log "MySQL root 连接成功"

  progress "创建数据库与用户..."
  mysql_cli <<EOF
CREATE DATABASE IF NOT EXISTS \`${MYSQL_DATABASE}\` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS '${MYSQL_USER}'@'localhost' IDENTIFIED BY '${MYSQL_PASSWORD}';
CREATE USER IF NOT EXISTS '${MYSQL_USER}'@'%' IDENTIFIED BY '${MYSQL_PASSWORD}';
ALTER USER '${MYSQL_USER}'@'localhost' IDENTIFIED BY '${MYSQL_PASSWORD}';
ALTER USER '${MYSQL_USER}'@'%' IDENTIFIED BY '${MYSQL_PASSWORD}';
GRANT ALL PRIVILEGES ON \`${MYSQL_DATABASE}\`.* TO '${MYSQL_USER}'@'localhost';
GRANT ALL PRIVILEGES ON \`${MYSQL_DATABASE}\`.* TO '${MYSQL_USER}'@'%';
FLUSH PRIVILEGES;
EOF
  log "数据库 ${MYSQL_DATABASE} 与用户 ${MYSQL_USER} 就绪"

  local sql_dir="${INSTALL_PREFIX}/sql"
  if [[ ! -d "$sql_dir" ]]; then
    warn "未找到 ${sql_dir}，跳过迁移（请手动执行 server/migrations）"
    return
  fi

  progress "按文件名顺序执行迁移..."
  local f
  # shellcheck disable=SC2012
  for f in $(ls "$sql_dir"/*.sql 2>/dev/null | sort); do
    detail "执行: $(basename "$f")"
    mysql_cli_app "$MYSQL_DATABASE" < "$f"
  done
  log "迁移执行完成"
}

dsn_value() {
  printf '%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local' \
    "$MYSQL_USER" "$MYSQL_PASSWORD" "$MYSQL_HOST" "$MYSQL_PORT" "$MYSQL_DATABASE"
}

write_config() {
  step_begin "写入配置文件与密钥"
  local token="$1" jwt_secret="$2"
  local dsn host_bind
  dsn="$(dsn_value)"
  host_bind="127.0.0.1"
  if $SKIP_WEB && $IS_LINUX; then
    host_bind="0.0.0.0"
  fi

  mkdir -p "$CONFIG_DIR"
  progress "生成 ${CONFIG_DIR}/config.yaml ..."
  if [[ -f "${INSTALL_PREFIX}/config.prod.yaml" ]]; then
    cp "${INSTALL_PREFIX}/config.prod.yaml" "${CONFIG_DIR}/config.yaml"
  else
    die "缺少 config.prod.yaml"
  fi

  # 便携 sed：用临时文件
  local cfg="${CONFIG_DIR}/config.yaml" tmp
  tmp="$(mktemp)"
  sed \
    -e "s|^  host:.*|  host: ${host_bind}|" \
    -e "s|^  dsn:.*|  dsn: \"${dsn}\"|" \
    -e "s|^  token:.*|  token: \"${token}\"|" \
    -e "s|^  jwt_secret:.*|  jwt_secret: \"${jwt_secret}\"|" \
    "$cfg" > "$tmp"
  mv "$tmp" "$cfg"
  log "config.yaml 写入完成"

  progress "生成环境变量文件..."
  if $IS_LINUX; then
    cat > "${CONFIG_DIR}/workbench.env" <<EOF
# Workbench 环境变量 — 请妥善保管（权限 600）
WORKBENCH_CONFIG=${CONFIG_DIR}/config.yaml
WORKBENCH_DSN=${dsn}
WORKBENCH_TOKEN=${token}
WORKBENCH_JWT_SECRET=${jwt_secret}
EOF
    chmod 600 "${CONFIG_DIR}/workbench.env"
    chmod 640 "${CONFIG_DIR}/config.yaml"
    chown root:workbench "${CONFIG_DIR}/workbench.env" "${CONFIG_DIR}/config.yaml"
  else
    cat > "${CONFIG_DIR}/workbench.env" <<EOF
# Workbench 环境变量 — 请妥善保管（权限 600）
export WORKBENCH_CONFIG=${CONFIG_DIR}/config.yaml
export WORKBENCH_DSN='${dsn}'
export WORKBENCH_TOKEN=${token}
export WORKBENCH_JWT_SECRET=${jwt_secret}
EOF
    chmod 600 "${CONFIG_DIR}/workbench.env" "${CONFIG_DIR}/config.yaml"
  fi
  log "环境变量文件写入完成"
}

install_systemd() {
  step_begin "注册 systemd 服务"
  local unit_src="${INSTALL_PREFIX}/systemd/workbench.service"
  [[ -f "$unit_src" ]] || die "缺少 systemd/workbench.service"

  cp "$unit_src" "/etc/systemd/system/${SERVICE}.service"
  systemctl daemon-reload
  systemctl enable "${SERVICE}"
  log "systemd 服务已注册并设为开机自启"
}

install_nginx() {
  step_begin "配置 Nginx 反向代理"
  if $SKIP_WEB; then
    warn "已跳过 Nginx (--skip-web)"
    return
  fi
  local ngx_src="${INSTALL_PREFIX}/nginx/workbench.conf"
  [[ -f "$ngx_src" ]] || die "缺少 nginx/workbench.conf"

  local tmp_conf
  tmp_conf="$(mktemp)"
  sed "s/listen 80 default_server/listen ${HTTP_PORT} default_server/" "$ngx_src" > "$tmp_conf"
  if $IS_LINUX; then
    # GNU sed
    sed -i "s/listen \\[::\\]:80 default_server/listen [::]:${HTTP_PORT} default_server/" "$tmp_conf"
  fi

  if [[ -d /etc/nginx/sites-available ]]; then
    cp "$tmp_conf" /etc/nginx/sites-available/workbench
    rm -f /etc/nginx/sites-enabled/default 2>/dev/null || true
    ln -sf /etc/nginx/sites-available/workbench /etc/nginx/sites-enabled/workbench
  else
    cp "$tmp_conf" /etc/nginx/conf.d/workbench.conf
  fi
  rm -f "$tmp_conf"

  nginx -t
  systemctl enable nginx 2>/dev/null || true
  systemctl reload nginx 2>/dev/null || systemctl restart nginx
  log "Nginx 已配置并重载"
}

install_launchd() {
  step_begin "注册 launchd 服务"
  local src="${INSTALL_PREFIX}/launchd/com.workbench.server.plist"
  local dest="${HOME}/Library/LaunchAgents/${LAUNCHD_LABEL}.plist"
  local token jwt_secret dsn
  # shellcheck disable=SC1090
  source "${CONFIG_DIR}/workbench.env"
  token="${WORKBENCH_TOKEN}"
  jwt_secret="${WORKBENCH_JWT_SECRET}"
  dsn="${WORKBENCH_DSN}"

  mkdir -p "${HOME}/Library/LaunchAgents"
  if [[ -f "$src" ]]; then
    sed \
      -e "s|__INSTALL_PREFIX__|${INSTALL_PREFIX}|g" \
      -e "s|__CONFIG_FILE__|${CONFIG_DIR}/config.yaml|g" \
      -e "s|__WORKBENCH_DSN__|${dsn}|g" \
      -e "s|__WORKBENCH_TOKEN__|${token}|g" \
      -e "s|__WORKBENCH_JWT_SECRET__|${jwt_secret}|g" \
      -e "s|__LOG_DIR__|${LOG_DIR}|g" \
      "$src" > "$dest"
  else
    # 无模板时内联生成
    cat > "$dest" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>${LAUNCHD_LABEL}</string>
  <key>ProgramArguments</key>
  <array><string>${INSTALL_PREFIX}/bin/workbench-server</string></array>
  <key>WorkingDirectory</key><string>${INSTALL_PREFIX}</string>
  <key>EnvironmentVariables</key>
  <dict>
    <key>WORKBENCH_CONFIG</key><string>${CONFIG_DIR}/config.yaml</string>
    <key>WORKBENCH_DSN</key><string>${dsn}</string>
    <key>WORKBENCH_TOKEN</key><string>${token}</string>
    <key>WORKBENCH_JWT_SECRET</key><string>${jwt_secret}</string>
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>${LOG_DIR}/server.stdout.log</string>
  <key>StandardErrorPath</key><string>${LOG_DIR}/server.stderr.log</string>
</dict>
</plist>
EOF
  fi

  launchctl bootout "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || true
  launchctl bootstrap "gui/$(id -u)" "$dest" 2>/dev/null || launchctl load -w "$dest"
  log "launchd 服务已注册"
}

write_shell_helper() {
  if ! $IS_DARWIN; then
    return
  fi
  if [[ ! -x "${INSTALL_PREFIX}/bin/workbench-shell" ]]; then
    warn "未找到 workbench-shell，跳过桌面启动脚本"
    return
  fi
  cat > "${INSTALL_PREFIX}/bin/start-desktop" <<EOF
#!/usr/bin/env bash
set -euo pipefail
export WORKBENCH_URL="\${WORKBENCH_URL:-http://127.0.0.1:7520}"
export WORKBENCH_SERVER_BIN="${INSTALL_PREFIX}/bin/workbench-server"
# shellcheck disable=SC1090
source "${CONFIG_DIR}/workbench.env" 2>/dev/null || true
exec "${INSTALL_PREFIX}/bin/workbench-shell"
EOF
  chmod 755 "${INSTALL_PREFIX}/bin/start-desktop"
  log "桌面启动脚本: ${INSTALL_PREFIX}/bin/start-desktop"
}

wait_for_service() {
  local url="$1" max="${2:-60}" i=0
  while [[ $i -lt $max ]]; do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
    i=$((i + 2))
  done
  return 1
}

start_services() {
  step_begin "启动服务"

  if $IS_LINUX; then
    systemctl restart mysql mysqld mariadb 2>/dev/null || true
    systemctl restart "${SERVICE}"
    sleep 2
    if systemctl is-active --quiet "${SERVICE}"; then
      log "workbench 服务运行中"
    else
      warn "服务可能未正常启动: journalctl -u ${SERVICE} -n 30"
    fi
  else
    launchctl kickstart -k "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || true
    sleep 2
    log "已请求 launchd 启动 workbench"
  fi
}

verify_install() {
  step_begin "健康检查"
  local health_url="http://127.0.0.1:7520/health"
  progress "探测 ${health_url} ..."
  if ! wait_for_service "$health_url" 60; then
    err "健康检查超时"
    if $IS_LINUX; then
      detail "排查: journalctl -u ${SERVICE} -n 50 --no-pager"
    else
      detail "排查: tail -n 50 ${LOG_DIR}/server.stderr.log"
    fi
    return 1
  fi
  log "/health: 正常"

  if $IS_LINUX && ! $SKIP_WEB; then
    local web_url="http://127.0.0.1:${HTTP_PORT}/"
    if wait_for_service "$web_url" 30; then
      log "Web 界面: 正常（Nginx → 127.0.0.1:7520）"
    else
      warn "Web 界面暂不可达（端口 ${HTTP_PORT}）"
    fi
  fi
  log "安装验证通过"
}

save_credentials() {
  step_begin "保存安装凭据"
  local token="$1"
  local cred="${CONFIG_DIR}/credentials.txt"
  cat > "$cred" <<EOF
Workbench 安装凭据摘要
========================
安装时间: $(date '+%Y-%m-%d %H:%M:%S %z')

Web 界面:     ${DOMAIN}/
健康检查:     ${DOMAIN}/health
API 前缀:     ${DOMAIN}/api/

X-Workbench-Token: ${token}

MySQL:
  host: ${MYSQL_HOST}:${MYSQL_PORT}
  database: ${MYSQL_DATABASE}
  user: ${MYSQL_USER}
  password: ${MYSQL_PASSWORD}

配置文件: ${CONFIG_DIR}/config.yaml
安装目录: ${INSTALL_PREFIX}

服务管理:
EOF
  if $IS_LINUX; then
    cat >> "$cred" <<EOF
  systemctl status ${SERVICE}
  systemctl restart ${SERVICE}
  journalctl -u ${SERVICE} -f
EOF
  else
    cat >> "$cred" <<EOF
  launchctl print gui/\$(id -u)/${LAUNCHD_LABEL}
  ${INSTALL_PREFIX}/bin/start-desktop
EOF
  fi
  cat >> "$cred" <<EOF

卸载:
  ${INSTALL_PREFIX}/uninstall.sh
EOF
  chmod 600 "$cred"
  log "凭据已保存至 ${cred}"
}

print_summary() {
  local token="$1"
  cat <<EOF

\033[1;32m╔══════════════════════════════════════════════════════════════╗
║                  Workbench 安装成功！                         ║
╚══════════════════════════════════════════════════════════════╝\033[0m

  \033[1mWeb 界面\033[0m     ${DOMAIN}/
  \033[1m健康检查\033[0m     ${DOMAIN}/health
  \033[1mToken\033[0m        ${token}
  \033[0;37m（亦保存在 ${CONFIG_DIR}/credentials.txt）\033[0m

  \033[1m快速测试:\033[0m
    curl -s http://127.0.0.1:7520/health

EOF
  if $IS_DARWIN && [[ -x "${INSTALL_PREFIX}/bin/workbench-shell" ]]; then
    cat <<EOF
  \033[1m打开桌面壳:\033[0m
    ${INSTALL_PREFIX}/bin/start-desktop

EOF
  fi
  if $IS_LINUX; then
    cat <<EOF
  \033[1m服务管理:\033[0m
    systemctl status ${SERVICE}
    journalctl -u ${SERVICE} -f

EOF
  fi
  printf '\033[0;32m安装全部完成，祝使用愉快！\033[0m\n\n'
}

main() {
  parse_args "$@"
  init_paths

  if $UNINSTALL; then
    if $IS_LINUX; then
      require_root_linux
    fi
    exec bash "$(dirname "${BASH_SOURCE[0]}")/uninstall.sh"
  fi

  # Linux 用户/目录步骤计入总数；Darwin 略不同但步骤文案仍清晰
  if $IS_LINUX; then
    TOTAL_STEPS=$((TOTAL_STEPS + 1))
  fi

  print_install_plan
  step_begin "环境预检与参数确认"
  require_root_linux
  require_platform
  detect_os_linux
  resolve_domain
  log "环境预检通过"

  install_system_deps
  if $IS_LINUX; then
    ensure_user_linux
  else
    ensure_dirs_darwin
  fi
  extract_package
  setup_mysql

  local token jwt_secret
  progress "生成安全凭据..."
  token="wb-$(rand_hex 16)"
  jwt_secret="$(rand_hex 32)"
  log "凭据生成完成"

  write_config "$token" "$jwt_secret"

  if $IS_LINUX; then
    install_systemd
    install_nginx
  else
    install_launchd
    write_shell_helper
  fi

  start_services

  if verify_install; then
    save_credentials "$token"
    print_summary "$token"
  else
    die "安装验证失败，请查看日志后重试"
  fi
}

main "$@"
