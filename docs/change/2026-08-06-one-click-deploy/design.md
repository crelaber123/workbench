# Workbench 一键部署设计

> 已确认（2026-08-06）：Linux + macOS；本机自动装 MySQL；macOS 一并装 shell；二进制包 + `--from-source`。

## 目标

参考 `k-agent` 的 `scripts/release/`，为 Workbench 提供：

1. **构建发布包**（`build-release.sh`）：预编译二进制 + Web static + SQL + 安装脚本  
2. **一键安装 / 卸载**（`install.sh` / `uninstall.sh`）：装依赖、部署、建库迁移、注册服务、探活  
3. **源码安装**（`--from-source`）：目标机装 Go/Node 后编译

不含：Docker 部署主路径、生产上线清单执行（仍走 `deploy-go-live.mdc`）。  
Windows 见 [2026-08-07-one-click-deploy-windows](../2026-08-07-one-click-deploy-windows/)。

## 平台差异

| 项 | Linux | macOS |
|----|-------|-------|
| 权限 | 需 root（`sudo`） | 应用可用户态；Homebrew 装 MySQL |
| 安装目录 | `/opt/workbench` | `$HOME/.local/opt/workbench` |
| 配置 | `/etc/workbench` | `$HOME/.workbench` |
| 日志 | `/var/log/workbench` | `$HOME/Library/Logs/Workbench` |
| 进程 | systemd `workbench.service` | launchd `com.workbench.server` |
| 反代 | Nginx（可 `--skip-web`） | 无，直连 `127.0.0.1:7520` |
| 产物 | `workbench-server` + static | + `workbench-shell` |
| MySQL | apt/dnf/yum `mysql-server` | `brew install mysql` |

## 目录与包结构

```
scripts/release/
  build-release.sh
  build-source-release.sh
  source-excludes.txt
  package/
    install.sh
    uninstall.sh
    README.md
    config.prod.yaml
    systemd/workbench.service
    nginx/workbench.conf
    launchd/com.workbench.server.plist
    sql/          # 构建时从 server/migrations 拷贝
```

二进制包示例：

```
workbench-{ver}-linux-amd64/
  install.sh, uninstall.sh, README.md, VERSION
  bin/workbench-server
  static/                 # Web 构建产物
  sql/*.sql
  config.prod.yaml
  systemd/, nginx/

workbench-{ver}-darwin-arm64/
  …同上…
  bin/workbench-shell
  launchd/
```

源码包：仓库子集（server/web/apps/shell + release 模板），无预编译二进制；安装时 `--from-source`。

## 安装流程

1. 预检（OS、权限、包管理器）  
2. 系统依赖：MySQL；Linux 另装 Nginx（除非 `--skip-web`）、curl  
3. 创建目录 / 系统用户（Linux：`workbench`）  
4. 部署二进制，或源码 rsync + 编译（server；macOS 再编 shell；源码需先 `build-web`）  
5. 启动 MySQL；创建库 `workbench`、用户；按序执行 `sql/*.sql`（`CREATE IF NOT EXISTS` 幂等）  
6. 写 `config.yaml` + env（生成 `WORKBENCH_TOKEN`、`WORKBENCH_JWT_SECRET`）  
7. 注册并启动服务；`curl /health`  
8. 打印访问地址与凭据摘要  

卸载：停服务、删 unit/plist、删安装与配置目录；**不删** MySQL 数据与系统包（可选 `--purge-db` 以后再做，首版不做）。

## 配置约定

- 生产模板：`config.prod.yaml` → 安装为配置目录下 `config.yaml`  
- Linux：`EnvironmentFile=/etc/workbench/workbench.env`，`WORKBENCH_CONFIG=/etc/workbench/config.yaml`  
- macOS：`WORKBENCH_CONFIG=$HOME/.workbench/config.yaml`  
- 默认监听 `127.0.0.1:7520`；`--skip-web` 时 Linux 可改为 `0.0.0.0:7520`  
- WorkingDirectory = 安装前缀，保证相对路径 `static/` 可用  

## 构建

`build-release.sh`：

- 平台：`linux/amd64`、`linux/arm64`、`darwin/amd64`、`darwin/arm64`（交互多选，默认当前 OS/arch + linux/amd64）  
- 先 `scripts/build-web.sh`，再交叉编译 server（`CGO_ENABLED=0`）  
- shell：**仅本机 darwin 构建**（CGO + WebView，不交叉）；打 darwin 包时若非 darwin 宿主则跳过 shell 并警告  
- 输出 `dist/workbench-{ver}-{os}-{arch}.tar.gz` + `.sha256`

## 成功标准

- 解压 Linux 包后 `sudo ./install.sh` 可完成并 `/health` 成功  
- macOS `./install.sh` 后 launchd 起服务、浏览器或 shell 可打开 UI  
- `--from-source` 在具备网络的机器上可编译安装  
- `uninstall` 后服务与安装目录清理干净，MySQL 库默认保留  
