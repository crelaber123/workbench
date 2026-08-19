# Workbench

本地优先的个人工作台：**今日总览 · 备忘与灵感 · 链接收藏 · 生活（习惯 / 纪念日 / 记账）· 小工具 · 多用户隔离**。

常驻 Go API + React Web（可由 API 同域托管）+ 可选桌面端（托盘 / 全局快捷键 / 窗口）。

[功能截图](#功能截图) · [特性](#特性) · [快速开始](#快速开始) · [架构](#架构) · [配置](#配置)

---

## 功能截图

截图目录：[`docs/screenshots/`](docs/screenshots/)。备忘示例正文见 [`memo-markdown-guide.md`](docs/screenshots/memo-markdown-guide.md)。

| 登录（主题可切换） | 今日总览 |
| --- | --- |
| ![登录](docs/screenshots/01-login.png) | ![今日](docs/screenshots/02-dashboard.png) |

| 备忘与灵感 · 查看 | 备忘 · 表格 / 代码 |
| --- | --- |
| ![备忘](docs/screenshots/03-memos.png) | ![格式](docs/screenshots/03-memos-formats.png) |

| 备忘 · Mermaid 流程图 | 抖音微信收藏 |
| --- | --- |
| ![Mermaid](docs/screenshots/03-memos-mermaid.png) | ![收藏](docs/screenshots/04-favorites.png) |

| 收藏 · 手机框预览 | 工具集 |
| --- | --- |
| ![预览](docs/screenshots/04-favorites-preview.png) | ![工具](docs/screenshots/05-tools.png) |

| 习惯打卡 | 纪念日 |
| --- | --- |
| ![习惯](docs/screenshots/08-habits.png) | ![纪念日](docs/screenshots/09-anniversaries.png) |

| 记账 | 用户管理（管理员） |
| --- | --- |
| ![记账](docs/screenshots/10-ledger.png) | ![用户](docs/screenshots/06-users.png) |

| 设置与外观主题 |
| --- |
| ![设置](docs/screenshots/07-settings.png) |

---

## 特性

- **今日总览**：时钟日历、最近备忘、待办、习惯打卡、临近纪念日、收藏与常用工具一屏收束
- **备忘与灵感**：Markdown / GFM、待办 / 置顶、嵌套文件夹、全文搜索、标签、Mermaid 预览
- **链接收藏**：剪贴板一键入库；抖音 / 微信 / 小红书 / 网页解析；来源图标；分类标签；手机框预览
- **生活 · 习惯**：每日目标、今日打卡（不可撤销）、月历完成率
- **生活 · 纪念日**：一次性或每年重复，提前提醒天数，今日展示临近项
- **生活 · 记账**：无账户模式；自定义分类；流水 + 月度汇总与图表（金额单位：分）
- **工具集**：开发 / 文本 / 效率 / 转换 / 娱乐 / 生活（骰子、房贷、BMI、世界时钟等）
- **账号体系**：JWT 登录；管理员开户；业务数据按 `user_id` 隔离（无自助注册）
- **外观**：侧栏可折叠；登录页与工作台同步主题；内置主题共 17 套——默认蓝、暗色、墨绿、暖砂、紫罗兰、石墨灰、日出橙、青瓷、玫瑰、水墨、樱粉、琥珀、冰川、抹茶、珊瑚、暮色、星夜
- **桌面端**：托盘常驻、唤起窗口、快捷键把剪贴板入库（业务仍走本机 HTTP API）

---

## 架构

Workbench 采用 **常驻 Go API + React Web + 可选桌面端**：业务与数据全部在服务端；桌面端只负责窗口、托盘与快捷键，用浏览器打开同一地址也可以用。

```
                    ┌──────────────────────┐
                    │  浏览器（可选）        │
                    │  打开 :7520           │
                    └──────────┬───────────┘
                               │
  ┌────────────────────────────┼────────────────────────────┐
  │  apps/shell（桌面端，可选）  │                            │
  │  托盘 · 全局快捷键 · 窗口   │                            │
  │  · 唤起窗口 / 剪贴板入库    │                            │
  │  · 不写 SQL、不做链接解析   │                            │
  └──────────────┬─────────────┘                            │
                 │ HTTP 本机（JWT / 机器 Token）              │
                 ▼                                          │
  ┌─────────────────────────────────────────────────────────┤
  │  server/  workbench-server（常驻）                       │
  │  ┌─────────────┐  ┌──────────────────────────────────┐  │
  │  │ 静态托管     │  │ REST /api                        │  │
  │  │ web/dist →  │  │ 鉴权 · 今日聚合 · 备忘 · 收藏     │  │
  │  │ server/static│  │ 生活模块 · 工具 · 用户管理        │  │
  │  └─────────────┘  └──────────────┬───────────────────┘  │
  └──────────────────────────────────┼──────────────────────┘
                                     │ GORM
                                     ▼
                          ┌────────────────────┐
                          │  MySQL 8（wb_*）    │
                          │  本机 / Compose /   │
                          │  可迁 NAS 或云      │
                          └────────────────────┘
```

**为何这样拆**

| 点 | 说明 |
|----|------|
| 业务在 API | 桌面端只做窗口展示；也可纯浏览器使用，解析与 CRUD 只维护一份 |
| 服务常驻 | 关掉窗口、托盘还在时，快捷键入库仍可打到本机 API |
| 同域托管 | `build-web.sh` 把前端打进 `server/static`，日常只需一个端口 |
| 数据可迁 | DSN 可改；表前缀 `wb_*`，按 `user_id` 隔离 |

**请求路径（API）**：`route` → `middleware`（鉴权 / RequestID）→ `api` → `service` → `dao` → MySQL。

**目录**

| 目录 | 职责 |
|------|------|
| `server/` | Gin + GORM API、迁移、`static` 静态资源、配置 |
| `web/` | React + TypeScript + Vite 源码 |
| `apps/shell/` | 桌面端：探测 `/health`、拉起 API、打开本地页面窗口 |
| `deployments/` | 本机 MySQL 等 Docker Compose |
| `scripts/` | 构建前端、启动桌面端、图标生成等 |
| `docs/screenshots/` | README 截图 |

配置默认读 `server/config.yaml`，也可 `~/.workbench/config.yaml` 或 `WORKBENCH_CONFIG`。

---

## 环境要求

- Go **1.22+**（以仓库 `go.mod` 为准）
- Node **20+**
- MySQL **8**
- macOS / Linux（桌面端当前以 macOS 开发为主）

---

## 快速开始

### 1. 数据库

任选一种方式准备 MySQL 8，库名建议 `workbench`。

#### 方式 A：Docker Compose

```bash
docker compose -f deployments/docker-compose.yml up -d
```

默认账号：`workbench` / `workbench`，库名 `workbench`，端口 `3306`（与 `server/config.example.yaml` 一致）。

#### 方式 B：本机已安装的 MySQL

```bash
# 登录后创建库（按你的 root 密码调整）
mysql -uroot -p -h127.0.0.1 -e "CREATE DATABASE IF NOT EXISTS workbench DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

若使用本机 root 连接，请在下一步把 `server/config.yaml` 的 `mysql.dsn` 改成对应账号，例如：

```text
root:你的密码@tcp(127.0.0.1:3306)/workbench?parseTime=true&charset=utf8mb4&loc=Local
```

#### 方式 C：仓库内用户态 mysqld（无 sudo，可选）

适合 macOS 本机已安装 `/usr/local/mysql` 的场景：

```bash
# 后台启动数据目录在 .data/mysql
nohup ./scripts/dev-mysql.sh >.data/mysqld.out 2>&1 &

mysql -uroot -h127.0.0.1 --socket="$PWD/.data/mysql.sock" \
  -e "CREATE DATABASE IF NOT EXISTS workbench DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

DSN 示例（socket）：

```text
root:@unix(/绝对路径/workbench/.data/mysql.sock)/workbench?parseTime=true&charset=utf8mb4&loc=Local
```

或继续用 TCP `127.0.0.1:3306`（脚本默认监听该端口）。

#### 初始化表结构

新库只需执行一次全量脚本：

```bash
# Docker / 本机 TCP（按实际账号改 -u -p）
mysql -uworkbench -pworkbench -h127.0.0.1 workbench < server/migrations/init.sql

# 本机 root 示例
# mysql -uroot -p -h127.0.0.1 workbench < server/migrations/init.sql
```

脚本会建齐全部业务表，并写入初始管理员 `admin` / `admin123`。

### 2. 配置

```bash
cd server
cp -n config.example.yaml config.yaml
# 编辑 mysql.dsn / auth.token（桌面端剪贴板入库）/ auth.jwt_secret
```

### 3. 启动 API

```bash
cd server
./scripts/dev.sh
# 或：go build -o ./tmp/workbench-server . && ./tmp/workbench-server
```

探活：

```bash
curl -s http://127.0.0.1:7520/health
```

### 4. 前端

开发：

```bash
cd web && npm i && npm run dev
```

单端口托管（推荐日常使用）：

```bash
./scripts/build-web.sh
cd server && ./tmp/workbench-server
# 打开 http://127.0.0.1:7520/
```

### 5. 桌面端（可选）

```bash
./scripts/start-desktop.sh
# 强制重建前端：
./scripts/start-desktop.sh --rebuild
```

剪贴板入库：

```bash
cd apps/shell && ./workbench-shell capture
```

桌面端需配置与 API 一致的 `auth.token`（`X-Workbench-Token`），或设置环境变量 `WORKBENCH_TOKEN` / `WORKBENCH_JWT`。

---

## 默认账号

执行用户鉴权 SQL 后：

| 用户名 | 密码 | 角色 |
|--------|------|------|
| `admin` | `admin123` | 管理员 |

**请登录后立即修改密码。** 管理员可在「用户管理」中创建普通用户；普通用户侧栏不显示该入口。

---

## 配置

主要文件：`server/config.yaml`（也可 `~/.workbench/config.yaml` / `WORKBENCH_CONFIG`）

| 项 | 说明 |
|----|------|
| `server.host` / `port` | 默认 `127.0.0.1:7520` |
| `mysql.dsn` | MySQL 连接串 |
| `auth.token` | 机器令牌（桌面端剪贴板入库用） |
| `auth.jwt_secret` | JWT 签名密钥（建议生产修改） |
| `shell.hotkey_*` | 唤起 / capture 快捷键说明 |

环境变量覆盖示例：`WORKBENCH_DSN`、`WORKBENCH_TOKEN`、`WORKBENCH_JWT_SECRET`、`WORKBENCH_URL`。

---

## 开发约定（摘要）

- API 前缀 `/api`；列表默认 **id 游标分页**
- 物理表名 `wb_*`；Go / 前端标识不带 `wb_` 前缀
- 软删：`deleted_at` 为秒级 Unix 时间戳，`0` 表示未删除
- 金额（记账）存 **分**（`bigint`），界面以元输入
- 新库初始化：`server/migrations/init.sql`

更细的规则见仓库 `.cursor/rules/`。

---

## 端口

| 服务 | 地址 |
|------|------|
| API + 静态前端 | `http://127.0.0.1:7520` |
| Vite 开发 | `npm run dev` 输出端口 |

---

## 许可证

尚未指定开源许可证。若你 fork / 二次分发，请先与维护者确认，或自行在仓库根目录补充 `LICENSE`。

---

## 致谢

构建于 [Gin](https://github.com/gin-gonic/gin)、[GORM](https://gorm.io/)、[React](https://react.dev/)、[Vite](https://vitejs.dev/) 等开源组件之上。
