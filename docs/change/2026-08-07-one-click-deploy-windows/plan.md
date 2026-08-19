# Windows 一键部署 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 为 Workbench 发布流程增加 Windows amd64 预编译 zip 与用户态 `install.ps1` / `uninstall.ps1`（含桌面壳）。

**Architecture:** 扩展 `scripts/release/build-release.sh` 与 `package/`；Windows 用 PowerShell 对齐 macOS 用户态路径与流程；MySQL 经 winget/choco；自启用任务计划 LogonTrigger。

**Tech Stack:** bash、PowerShell 5.1+、Go 交叉编译、winget/choco、Windows Task Scheduler、WebView2

---

### Task 1: design/README 与 package 文档

**Files:**
- Create: `docs/change/2026-08-07-one-click-deploy-windows/README.md`（已有 design/plan）
- Modify: `scripts/release/package/README.md`
- Modify: `docs/change/2026-08-06-one-click-deploy/README.md`（加 Windows 一行指针）

**Step 1:** 写本变更 README 用法摘要。

**Step 2:** 更新 package README：系统要求表加 Windows；快速安装加 zip + `install.ps1`；包结构注明 Windows 文件。

**Step 3:** 旧 one-click-deploy README 链到本目录。

---

### Task 2: install.ps1

**Files:**
- Create: `scripts/release/package/install.ps1`

**Step 1:** 实现参数：`-MysqlUser`、`-MysqlPassword`、`-MysqlDatabase`、`-MysqlHost`、`-MysqlPort`、`-MysqlRootPassword`、`-SkipDeps`、`-Uninstall`、`-Help`（无 FromSource）。

**Step 2:** 路径：`InstallPrefix=$env:LOCALAPPDATA\Workbench`，`ConfigDir=$env:USERPROFILE\.workbench`，`LogDir=$InstallPrefix\logs`；任务名 `WorkbenchServer`。

**Step 3:** 步骤：依赖（MySQL winget→choco、WebView2 检测）→ 部署 bin/static/sql → 建库迁移 → 写 config/env/credentials → 注册任务计划 → `start-desktop.cmd` → 启动探活。

**Step 4:** `-Uninstall` 时转调同目录 `uninstall.ps1`。

---

### Task 3: uninstall.ps1

**Files:**
- Create: `scripts/release/package/uninstall.ps1`

**Step 1:** 停 `workbench-server`/`workbench-shell` 进程；删除任务计划；删除 InstallPrefix、ConfigDir；保留 MySQL。

**Step 2:** 确认提示（与 sh 一致，可 `-Force` 跳过）。

---

### Task 4: build-release.sh 支持 windows zip

**Files:**
- Modify: `scripts/release/build-release.sh`

**Step 1:** `PLATFORM_OPTIONS` 增加 `windows/amd64|Windows x86_64|zip 一键安装包（含 shell）`。

**Step 2:** `copy_common_assets`：始终拷贝 ps1；或分平台拷贝。Windows staging 含 install.ps1/uninstall.ps1，可不强制 chmod sh。

**Step 3:** `build_one`：windows 时 server 输出 `.exe`；shell 仅宿主 Windows 时编；归档用 `zip -r`（无 zip 则 python zipfile）。

**Step 4:** 结束日志加 Windows 安装提示。

---

### Task 5: 验证

**Step 1:** `bash -n scripts/release/build-release.sh`

**Step 2:** `./scripts/release/build-release.sh -y 0.0.0-windows-test windows amd64`（本机 mac 预期：产出 zip，无 shell，有 server.exe）

**Step 3:** 列出 zip 内容确认 install.ps1、bin/workbench-server.exe、static、sql。

**Step 4:** 若有 `pwsh`，对 install/uninstall.ps1 做解析检查。
