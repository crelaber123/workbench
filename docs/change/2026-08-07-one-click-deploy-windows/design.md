# Workbench 一键部署 — Windows 扩展

> 已确认（2026-08-07）：方案 1；用户态常驻；winget/choco 装 MySQL；仅预编译 zip + 桌面壳；无 `--FromSource`。

## 目标

在现有 Linux / macOS 一键部署（`scripts/release/`）上增加 **Windows amd64**：

1. `build-release.sh` 产出 `workbench-{ver}-windows-amd64.zip`
2. 包内 `install.ps1` / `uninstall.ps1`：装 MySQL、部署二进制、建库迁移、用户态自启、探活、启动桌面壳
3. 含 `workbench-shell.exe`（仅 Windows 宿主可编入）

不含：Windows 服务、Nginx、源码安装、arm64。

## 平台差异（相对 macOS）

| 项 | macOS | Windows |
|----|-------|---------|
| 安装脚本 | `install.sh` | `install.ps1` |
| 包格式 | tar.gz | zip |
| 安装目录 | `$HOME/.local/opt/workbench` | `%LOCALAPPDATA%\Workbench` |
| 配置 | `$HOME/.workbench` | `%USERPROFILE%\.workbench` |
| 日志 | `$HOME/Library/Logs/Workbench` | `%LOCALAPPDATA%\Workbench\logs` |
| 进程 | launchd | 任务计划（LogonTrigger，当前用户） |
| MySQL | Homebrew | winget → choco |
| 壳依赖 | WebView（系统） | WebView2 Runtime |
| 产物后缀 | 无 | `.exe` |

## 包结构

```
workbench-{ver}-windows-amd64/
  README.md, install.ps1, uninstall.ps1, VERSION
  bin/workbench-server.exe
  bin/workbench-shell.exe          # 仅 Windows 宿主构建时
  static/, sql/, config.prod.yaml
```

## 安装流程

1. 预检（PowerShell、可写 LocalAppData）
2. MySQL（可连则跳过安装；否则 winget / choco）+ WebView2 提示
3. 部署到安装前缀
4. 建库、迁移、写 config / env / credentials
5. 注册登录自启任务；写 `start-desktop.cmd`
6. 启动 server → `/health` → 可选开 shell

卸载：停进程、删任务、删安装与配置目录；保留 MySQL 数据。

## 构建

- `windows/amd64` 加入平台列表
- server：`CGO_ENABLED=0` 交叉编译 → `workbench-server.exe`
- shell：仅 `GOOS=windows` 且宿主为 Windows 时 CGO 编译；否则警告跳过
- 归档：`zip`（非 tar.gz）

## 成功标准

- 非 Windows 宿主：`build-release.sh … windows amd64` 产出含 server.exe 的 zip（可无 shell）
- Windows 宿主：zip 含 shell.exe；`.\install.ps1` 后 `/health` 成功、任务计划存在、壳可开
- `.\uninstall.ps1` 清理干净，MySQL 库默认保留
