# Workbench 安装包说明

个人工作台（API + Web UI；macOS / Windows 含桌面壳）。解压后运行安装脚本即可一键部署。

---

## 系统要求

| 项目 | Linux | macOS | Windows |
|------|-------|-------|---------|
| 权限 | root / sudo | 用户态（Homebrew 装 MySQL） | 用户态（winget/choco 装 MySQL） |
| 架构 | amd64 / arm64 | amd64 / arm64 | amd64 |
| 内存 | 建议 ≥ 2 GB | 建议 ≥ 2 GB | 建议 ≥ 2 GB |
| 依赖 | MySQL 8、Nginx（可跳过） | Homebrew MySQL | MySQL 8、WebView2 |
| 安装脚本 | `install.sh` | `install.sh` | `install.ps1` |
| 包格式 | tar.gz | tar.gz | zip |

### 依赖组件

| 组件 | 用途 |
|------|------|
| MySQL 8 | 业务数据 |
| Nginx（仅 Linux） | 反向代理到 `127.0.0.1:7520` |
| workbench-shell（darwin / windows 包） | 托盘 / 快捷键 / WebView |
| WebView2（仅 Windows） | 桌面壳运行时 |

后端托管 Web 静态资源；默认监听 `127.0.0.1:7520`。Windows 无 Nginx，直连 API。

---

## 包内文件（二进制包）

**Linux / macOS（tar.gz）**

```
workbench-{version}-{os}-{arch}/
├── README.md
├── install.sh
├── uninstall.sh
├── VERSION
├── bin/workbench-server
├── bin/workbench-shell          # 仅 darwin
├── static/
├── sql/
├── config.prod.yaml
├── systemd/workbench.service
├── nginx/workbench.conf
└── launchd/com.workbench.server.plist
```

**Windows（zip）**

```
workbench-{version}-windows-amd64/
├── README.md
├── install.ps1
├── uninstall.ps1
├── VERSION
├── bin/workbench-server.exe
├── bin/workbench-shell.exe      # 仅 Windows 宿主构建时打入
├── static/
├── sql/
└── config.prod.yaml
```

---

## 快速安装

```bash
# 在源码仓库构建
./scripts/release/build-release.sh 1.0.0 -y

# Linux
tar xzf dist/workbench-1.0.0-linux-amd64.tar.gz
cd workbench-1.0.0-linux-amd64
sudo ./install.sh

# macOS
tar xzf dist/workbench-1.0.0-darwin-arm64.tar.gz
cd workbench-1.0.0-darwin-arm64
./install.sh

# Windows 包（可在 macOS/Linux 交叉编 server；shell 需 Windows 本机）
./scripts/release/build-release.sh -y 1.0.0 windows amd64
```

```powershell
# Windows
Expand-Archive .\workbench-1.0.0-windows-amd64.zip
cd workbench-1.0.0-windows-amd64
.\install.ps1
```

源码安装（仅 Linux / macOS）：

```bash
./scripts/release/build-source-release.sh
tar xzf dist/workbench-source.tar.gz
cd workbench-source
sudo ./install.sh --from-source    # Linux
# 或
./install.sh --from-source         # macOS
```

安装完成后终端会输出 Web 地址、`X-Workbench-Token` 与凭据文件路径。

---

## 安装选项

### Linux / macOS（`install.sh`）

| 选项 | 说明 |
|------|------|
| `--from-source` | 源码编译安装 |
| `--skip-build-deps` | 跳过 Go/Node 安装 |
| `--package PATH` | 从本地 tar.gz 安装 |
| `--package-url URL` | 从 URL 下载后安装 |
| `--domain URL` | 对外访问地址 |
| `--http-port PORT` | Nginx 端口（Linux），默认 80 |
| `--mysql-user` / `--mysql-password` / `--mysql-database` | 业务库账号 |
| `--mysql-root-password` | root 密码（新建实例常为空） |
| `--skip-deps` | 跳过 MySQL / Nginx / brew 安装 |
| `--skip-web` | 不装 Nginx；Linux API 监听 `0.0.0.0:7520` |
| `--uninstall` | 卸载 |
| `-h, --help` | 帮助 |

### Windows（`install.ps1`）

| 选项 | 说明 |
|------|------|
| `-MysqlUser` / `-MysqlPassword` / `-MysqlDatabase` | 业务库账号 |
| `-MysqlHost` / `-MysqlPort` / `-MysqlRootPassword` | 连接与 root |
| `-SkipDeps` | 跳过 MySQL / WebView2 安装 |
| `-Uninstall` | 卸载 |
| `-Help` | 帮助 |

首版 Windows **不支持** `-FromSource`。

---

## 安装后目录

| 路径 | Linux | macOS | Windows |
|------|-------|-------|---------|
| 程序 | `/opt/workbench` | `~/.local/opt/workbench` | `%LOCALAPPDATA%\Workbench` |
| 配置 | `/etc/workbench` | `~/.workbench` | `%USERPROFILE%\.workbench` |
| 日志 | `/var/log/workbench` | `~/Library/Logs/Workbench` | `%LOCALAPPDATA%\Workbench\logs` |

---

## 访问与验证

```bash
curl -s http://127.0.0.1:7520/health
```

```powershell
Invoke-WebRequest http://127.0.0.1:7520/health
```

浏览器打开安装摘要中的 Web 地址。

```bash
# macOS
~/.local/opt/workbench/bin/start-desktop
```

```powershell
# Windows
& "$env:LOCALAPPDATA\Workbench\bin\start-desktop.cmd"
```

---

## 服务管理

**Linux**

```bash
sudo systemctl status workbench
sudo systemctl restart workbench
sudo journalctl -u workbench -f
```

**macOS**

```bash
launchctl print "gui/$(id -u)/com.workbench.server"
tail -f ~/Library/Logs/Workbench/server.stderr.log
```

**Windows**

```powershell
Get-ScheduledTask -TaskName WorkbenchServer
Start-ScheduledTask -TaskName WorkbenchServer
Get-Content "$env:LOCALAPPDATA\Workbench\logs\server.stderr.log" -Tail 50
```

---

## 卸载

```bash
# Linux
sudo ./uninstall.sh
# 或
sudo ./install.sh --uninstall

# macOS
./uninstall.sh
```

```powershell
# Windows
.\uninstall.ps1
# 或
.\install.ps1 -Uninstall
```

卸载**不会**删除 MySQL 数据与系统级 mysql/nginx 软件包。

---

## 安全建议

- 生产环境妥善保管 `credentials.txt` 与 `workbench.env`
- 对外服务建议在前置反向代理配置 HTTPS
- 定期备份 MySQL `workbench` 库
