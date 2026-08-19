#!/usr/bin/env bash
#
# Workbench — 卸载脚本
# 移除服务与应用文件；默认保留 MySQL 数据及系统软件包。
#
set -euo pipefail

OS_NAME="$(uname -s)"
SERVICE="workbench"
LAUNCHD_LABEL="com.workbench.server"
TOTAL_STEPS=6
STEP=0

IS_DARWIN=false
IS_LINUX=false
INSTALL_PREFIX=""
CONFIG_DIR=""
LOG_DIR=""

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
      die "不支持的操作系统: ${OS_NAME}"
      ;;
  esac
}

print_banner() {
  printf '\n\033[1;35m╔══════════════════════════════════════════════════╗\033[0m\n'
  printf '\033[1;35m║         Workbench 卸载程序                       ║\033[0m\n'
  printf '\033[1;35m╚══════════════════════════════════════════════════╝\033[0m\n'
  detail "将移除: ${INSTALL_PREFIX}"
  detail "将移除: ${CONFIG_DIR}"
  detail "将移除: ${LOG_DIR}"
  if $IS_LINUX; then
    detail "将移除: systemd 服务 ${SERVICE}"
    detail "将移除: Nginx 站点配置"
  else
    detail "将移除: launchd ${LAUNCHD_LABEL}"
  fi
  warn "不会删除: MySQL 数据与系统级软件包"
  printf '\n'
}

confirm_uninstall() {
  step_begin "确认卸载操作"

  if $IS_LINUX; then
    [[ "${EUID:-$(id -u)}" -eq 0 ]] || die "请使用 root 权限运行: sudo $0"
    log "root 权限验证通过"
  fi

  if [[ ! -d "$INSTALL_PREFIX" ]]; then
    warn "未检测到安装目录 ${INSTALL_PREFIX}"
    read -r -p "  是否仍继续清理残留配置？[y/N] " ans
    case "${ans:-}" in
      y|Y|yes|YES) ;;
      *) detail "已取消卸载"; exit 0 ;;
    esac
    return
  fi

  printf '\n'
  read -r -p "  确认卸载 Workbench？[y/N] " ans
  case "${ans:-}" in
    y|Y|yes|YES) log "用户已确认卸载" ;;
    *) detail "用户取消，卸载已中止"; exit 0 ;;
  esac
}

stop_service() {
  step_begin "停止服务"

  if $IS_LINUX; then
    if [[ -f "/etc/systemd/system/${SERVICE}.service" ]]; then
      systemctl stop "${SERVICE}" 2>/dev/null || true
      systemctl disable "${SERVICE}" 2>/dev/null || true
      log "systemd 服务已停止并禁用"
    else
      warn "未找到 systemd 服务，跳过"
    fi
  else
    launchctl bootout "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || \
      launchctl unload "${HOME}/Library/LaunchAgents/${LAUNCHD_LABEL}.plist" 2>/dev/null || true
    rm -f "${HOME}/Library/LaunchAgents/${LAUNCHD_LABEL}.plist"
    log "launchd 服务已卸载"
  fi
}

remove_systemd() {
  if ! $IS_LINUX; then
    return
  fi
  step_begin "移除 systemd 服务单元"
  rm -f "/etc/systemd/system/${SERVICE}.service"
  systemctl daemon-reload
  log "systemd 已重新加载"
}

remove_nginx() {
  if ! $IS_LINUX; then
    return
  fi
  step_begin "移除 Nginx 站点配置"
  local removed=false
  if [[ -f /etc/nginx/sites-enabled/workbench ]] || [[ -f /etc/nginx/sites-available/workbench ]]; then
    rm -f /etc/nginx/sites-enabled/workbench /etc/nginx/sites-available/workbench
    removed=true
  fi
  if [[ -f /etc/nginx/conf.d/workbench.conf ]]; then
    rm -f /etc/nginx/conf.d/workbench.conf
    removed=true
  fi
  if $removed; then
    if nginx -t 2>/dev/null; then
      systemctl reload nginx 2>/dev/null || true
      log "Nginx 已重载"
    else
      warn "Nginx 配置校验失败，请手动检查"
    fi
  else
    warn "未找到 Workbench Nginx 配置"
  fi
}

remove_files() {
  step_begin "删除应用文件与配置"

  if [[ -d "$INSTALL_PREFIX" ]]; then
    rm -rf "${INSTALL_PREFIX}"
    log "已删除 ${INSTALL_PREFIX}"
  else
    warn "安装目录不存在，跳过"
  fi

  if [[ -d "$CONFIG_DIR" ]]; then
    # 保留可能的用户偏好 prefs，但默认整目录删除（安装写入的凭据/配置）
    rm -rf "${CONFIG_DIR}"
    log "已删除 ${CONFIG_DIR}"
  fi

  if [[ -d "$LOG_DIR" ]]; then
    rm -rf "${LOG_DIR}"
    log "已删除 ${LOG_DIR}"
  fi
}

remove_user() {
  if ! $IS_LINUX; then
    return
  fi
  step_begin "清理系统用户"
  if id workbench &>/dev/null; then
    userdel workbench 2>/dev/null || true
    log "系统用户 workbench 已删除"
  else
    warn "系统用户 workbench 不存在"
  fi
}

print_summary() {
  cat <<EOF

\033[1;32m╔══════════════════════════════════════════════════════════════╗
║                  Workbench 卸载完成                           ║
╚══════════════════════════════════════════════════════════════╝\033[0m

  \033[1;32m✔\033[0m 服务与应用文件已移除
  \033[1;33m⚠\033[0m MySQL 数据 \033[1;33m未删除\033[0m
  \033[1;33m⚠\033[0m 系统软件包 mysql / nginx \033[1;33m未卸载\033[0m

\033[0;32m卸载全部完成。\033[0m

EOF
}

main() {
  init_paths
  if $IS_LINUX; then
    TOTAL_STEPS=7
  fi
  print_banner
  confirm_uninstall
  stop_service
  if $IS_LINUX; then
    remove_systemd
    remove_nginx
  fi
  remove_files
  remove_user
  print_summary
}

main "$@"
