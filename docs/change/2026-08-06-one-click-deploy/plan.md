# Workbench 一键部署 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use executing-plans to implement this plan task-by-task.

**Goal:** 为 Workbench 增加对齐 k-agent 的 Linux/macOS 一键构建与安装脚本（二进制 + 源码模式）。

**Architecture:** `scripts/release/build-release.sh` 产出 tar.gz；包内 `install.sh`/`uninstall.sh` 按 OS 安装 MySQL、部署二进制或源码编译、迁移、systemd/launchd、Nginx（Linux）。

**Tech Stack:** bash、Go 1.25（server）、Node/Vite（web）、Homebrew/apt/dnf MySQL、systemd、launchd、Nginx

---

### Task 1: 发布包静态模板

**Files:**
- Create: `scripts/release/package/config.prod.yaml`
- Create: `scripts/release/package/systemd/workbench.service`
- Create: `scripts/release/package/nginx/workbench.conf`
- Create: `scripts/release/package/launchd/com.workbench.server.plist`
- Create: `scripts/release/source-excludes.txt`

**Step 1:** 写入生产配置模板（server/mysql/auth/capture/shell），密钥占位 `CHANGE_ME`。

**Step 2:** systemd unit：User=workbench，WorkingDirectory=/opt/workbench，EnvironmentFile，ExecStart 二进制，After=mysql。

**Step 3:** Nginx 反代 `127.0.0.1:7520`，listen 80。

**Step 4:** launchd plist 模板用占位符 `__INSTALL_PREFIX__`、`__HOME__`、`__CONFIG__`。

**Step 5:** source-excludes 排除 `.git`、`node_modules`、`dist`、`.cursor`、本地 `config.yaml` 密钥等。

---

### Task 2: install.sh / uninstall.sh

**Files:**
- Create: `scripts/release/package/install.sh`
- Create: `scripts/release/package/uninstall.sh`

**Step 1:** 对齐 k-agent 的 step/log 风格；解析 `--from-source`、`--package`、`--package-url`、`--domain`、`--http-port`、`--mysql-*`、`--skip-deps`、`--skip-web`、`--uninstall`、`--help`。

**Step 2:** Linux：require root；装 mysql-server/nginx；用户 workbench；`/opt`+`/etc`+`/var/log`。

**Step 3:** Darwin：用户态前缀 `$HOME/.local/opt/workbench`；brew 装 mysql；launchd。

**Step 4:** 部署二进制或源码编译；拷贝 static/sql；顺序执行 sql；写 config+env；启服务；`/health`。

**Step 5:** uninstall 停服务、删文件/unit，保留 MySQL 数据。

---

### Task 3: build-release.sh + build-source-release.sh

**Files:**
- Create: `scripts/release/build-release.sh`
- Create: `scripts/release/build-source-release.sh`
- Create: `scripts/release/package/README.md`

**Step 1:** build-web → 交叉编 server → 本机 darwin 编 shell → 组装 staging → tar.gz + sha256。

**Step 2:** 源码包 rsync + excludes + 拷贝 package 模板与 install 脚本。

**Step 3:** README 写系统要求、快速安装、选项、目录、卸载。

---

### Task 4: 验证

**Step 1:** `bash -n` 校验所有脚本语法。

**Step 2:** 在本机跑 `./scripts/release/build-release.sh -y`（当前平台）确认产出 tar.gz，包内含 install.sh、bin、static、sql。

**Step 3:** 不在本机执行真实 `sudo install`（避免改系统）；语法与打包验证即可。
