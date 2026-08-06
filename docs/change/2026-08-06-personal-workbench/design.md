# 个人工作台（Workbench）完整设计方案

> 日期：2026-08-06  
> 架构选型：**方案 3 — 常驻 Go API + 薄桌面壳**  
> 状态：设计已确认；执行计划见同目录 `plan.md`（待 ABC）  
> 变更目录：`docs/change/2026-08-06-personal-workbench/`

---

## 0. 仓库规则对齐

本设计遵守并依赖以下 Cursor 规则（由金麻雀助手端规则改写）：

| 规则 | 作用 |
|------|------|
| `workspace.mdc` | 目录、完整交付、`docs/change` |
| `database.mdc` | `wb_` 表前缀、`deleted_at` bigint、COMMENT/默认值 |
| `server.mdc` | Go 分层、GORM DAO、错误码、游标分页、热重载 |
| `web.mdc` | React 对接 `/api`、游标列表、空错态 |
| `shell.mdc` | 薄壳边界：托盘/快捷键/拉起 API，禁止业务 |
| `workflow-brainstorming.mdc` | 方案 → AB → 计划；ABC 执行 |
| `deploy-go-live.mdc` | 上线/打包先清单再执行 |

头脑风暴与计划文档**只放本目录**（`design.md` / `plan.md` / `sql/`），不再使用 `docs/plans/`。

---

## 1. 产品定位

把日常高频信息收拢到一个桌面工作台：**今日总览**为入口，覆盖备忘录、链接收藏（抖音/微信/网页）、小工具集；托盘常驻、快捷键唤起与一键入库。

**成功标准（v1）：**
- 开机后 API 可自启（或登录时启动），薄壳随时唤起
- 打开即见今日总览（待办摘要 + 最近收藏 + 常用工具）
- 全局快捷键把剪贴板链接解析入库（抖音/微信/通用 URL）
- 备忘可建、编、搜、打标签；工具可用 4 个以上
- 数据在本机 MySQL，连接配置可改，便于日后迁 NAS/云

---

## 2. 架构总览（方案 3）

```
┌─────────────────────────────────────────────────────────┐
│  薄桌面壳 apps/shell（Tray + Hotkey + WebView）            │
│  · 不承载业务逻辑（见 shell.mdc）                          │
│  · 加载 http://127.0.0.1:<port>/                          │
│  · 快捷键：唤起窗口 / 保存剪贴板为收藏                     │
└──────────────────────────┬──────────────────────────────┘
                           │ HTTP（本机）
┌──────────────────────────▼──────────────────────────────┐
│  workbench-server（server/，与 web/ 同级）                   │
│  · REST /api + 静态前端托管                                 │
│  · 收藏解析、备忘 CRUD、工具、今日聚合                       │
│  · 开机自启 / launchd（macOS）                             │
└──────────────────────────┬──────────────────────────────┘
                           │ GORM
┌──────────────────────────▼──────────────────────────────┐
│  MySQL 8（开发期本机 Compose → 可迁 NAS/云）                │
│  · 物理表前缀 wb_*（见 database.mdc）                       │
└─────────────────────────────────────────────────────────┘

可选：~/.workbench/cache（封面图等）
配置：~/.workbench/config.yaml（DSN、端口、快捷键）
```

### 为何选方案 3

| 点 | 说明 |
|----|------|
| 壳可换 | 业务在 Go，壳可用 Wails / Tauri / Electron，甚至纯浏览器调试 |
| 多端预留 | 以后多设备连同一 MySQL 或加同步层时 API 可复用 |
| 生命周期清晰 | 服务常驻保证快捷键入库时 API 一定在；壳可关窗留托盘 |
| 代价 | 端口、自启、单实例、壳与 API 启动顺序 |

### 进程与启动顺序

1. **API 先起**（独立二进制 `workbench-server`）
2. 壳启动时探测 `GET /health`；失败则拉起 API 或提示「服务未运行」
3. 单实例：API 用文件锁 / pid；壳用系统单实例

---

## 3. 技术栈

| 层 | 选型 | 说明 |
|----|------|------|
| API | Go 1.22+，目录 **`server/`** | Gin 或 chi；**GORM**；独立 `go.mod`（与 `server.mdc` 一致） |
| DB | MySQL 8 | Docker Compose；配置可换主机 |
| 前端 | React + TypeScript + Vite | API 同域托管或 Vite 代理 |
| 薄壳 | Wails（首选）或 Tauri | 仅壳；业务走 HTTP |
| 配置 | YAML + env | `WORKBENCH_DSN` 等 |
| 日志 | slog/zap → 文件 + stdout | `~/.workbench/logs/`；含 **traceId** |

> 薄壳：窗口、托盘、快捷键、剪贴板 → `POST /api/favorites/capture`。  
> **禁止**在壳里写 SQL 或平台解析。

---

## 4. 信息架构与界面

### 4.1 导航

| 路由 | 名称 | 职责 |
|------|------|------|
| `/` | 今日 | 总览 |
| `/memos` | 备忘 | 列表 + 编辑 |
| `/favorites` | 收藏 | 统一链接库 |
| `/tools` | 工具 | 小工具面板 |
| `/settings` | 设置 | 测库、快捷键说明、关于 |

### 4.2 今日总览

- **待办摘要**：未完成待办 Top N +「全部」
- **最近收藏**：时间倒序，带来源标签
- **常用工具**：近 7 日使用频次 Top 入口

### 4.3 托盘菜单

- 打开工作台
- 保存剪贴板为收藏
- 快速新建备忘（可选）
- 退出（仅退壳 / 壳+API，可配置）

---

## 5. 功能模块详设

### 5.1 备忘录

**v1：** 创建/编辑/软删/归档；Markdown 纯文本；标题、正文、标签、置顶、待办与完成；搜索（FULLTEXT 或 LIKE）。

**非目标：** 协同、复杂富文本、大附件、加密笔记。

### 5.2 链接收藏

1. 复制分享文案/链接  
2. 壳快捷键 → `POST /api/favorites/capture` `{ "raw": "..." }`  
3. Server：抽 URL → 识别来源 → og/标题（可降级）→ 写入 `wb_favorite`  
4. 通知成功标题；失败仍尽量保存 raw + url  

**来源：** `douyin` | `wechat` | `web` | `unknown`  

| 来源 | v1 策略 |
|------|---------|
| web | `og:title` / `og:image` / `<title>` |
| douyin | 抽短链、跟重定向；og 优先；失败存链 |
| wechat | 同 og；不可访问则手改标题 |
| unknown | 原文进 `raw_text` |

不做登录态爬取；超时可配。

### 5.3 工具集

1. JSON 格式化/压缩/校验  
2. 时间戳 ↔ 日期时间  
3. Base64  
4. UUID  

统一 `POST /api/tools/{name}`，并写入 `wb_tool_usage`（列名 `tool`，禁止 `tool_key`）。

### 5.4 系统

- 默认快捷键：`Cmd+Shift+W` 显隐；`Cmd+Shift+S` 收藏  
- `/health`、`/version`  
- 设置页测 MySQL；改端口需重启 API  

---

## 6. 数据模型（MySQL）

规范见 **`database.mdc`**：表前缀 `wb_`；`deleted_at` 为 **bigint**，`0`=未删；字段均有 COMMENT 与显式 DEFAULT。

完整建表脚本：`sql/001_init.sql`（摘要如下）。

| 物理表 | Go Model | 用途 |
|--------|----------|------|
| `wb_memo` | `Memo` | 备忘 |
| `wb_tag` | `Tag` | 标签 |
| `wb_memo_tag` | `MemoTag` | 备忘-标签 |
| `wb_favorite` | `Favorite` | 收藏 |
| `wb_tool_usage` | `ToolUsage` | 工具使用记录 |

要点：
- `wb_favorite.source`：`varchar(32)` + COMMENT 枚举说明（或 ENUM，COMMENT 仍列全取值）
- `wb_tool_usage.tool`：`varchar(32)`，如 `json` / `timestamp` / `base64` / `uuid`
- 软删查询：`Unscoped()` + `deleted_at = 0`

### 配置（非 DB）

```yaml
server:
  host: 127.0.0.1
  port: 7520
mysql:
  dsn: "workbench:workbench@tcp(127.0.0.1:3306)/workbench?parseTime=true&charset=utf8mb4"
capture:
  timeout_sec: 8
  user_agent: "Workbench/1.0"
shell:
  hotkey_toggle: "Cmd+Shift+W"
  hotkey_capture: "Cmd+Shift+S"
```

---

## 7. API 草案

基础：`http://127.0.0.1:7520`  
- 健康：`GET /health`  
- 业务：`/api/*`  
- v1 可选 `X-Workbench-Token`  

入参一律 **`XxxReq` 结构体绑定**（`server.mdc`）。  
列表响应：`{ list, hasMore }`，**游标分页**（`cursor` = 上一页末条 `id`）。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/version` | 版本 |
| GET | `/api/dashboard` | 今日聚合（无分页） |
| GET/POST | `/api/memos` | 列表（cursor）/ 创建 |
| GET/PATCH/DELETE | `/api/memos/:id` | 详情 / 更新 / 软删 |
| GET | `/api/memos/search?q=` | 搜索（cursor） |
| GET/POST | `/api/favorites` | 列表（cursor、source、q）/ 手动创建 |
| POST | `/api/favorites/capture` | `{ raw }` |
| PATCH/DELETE | `/api/favorites/:id` | 更新 / 软删 |
| POST | `/api/tools/json` 等 | 工具 |
| POST | `/api/settings/test-db` | 测 DSN |

`GET /api/dashboard` 示意：

```json
{
  "todos": [{ "id": 1, "title": "...", "isDone": false }],
  "recentFavorites": [{ "id": 1, "title": "...", "source": "douyin", "url": "..." }],
  "frequentTools": [{ "tool": "json", "count": 12 }]
}
```

JSON 字段用业务语义命名；**不下发**样式相关字段。

---

## 8. 目录结构

```
workbench/
├── .cursor/rules/          # workspace / database / server / web / shell / workflow / deploy
├── docs/change/            # 按次变更（本设计所在）
├── server/                 # Go API 全部（与 web/ 同级）
│   ├── main.go
│   ├── api/                # handler + request/bind
│   ├── service/
│   ├── dao/
│   ├── model/
│   ├── route/
│   ├── middleware/
│   ├── util/
│   ├── internal/           # 仅 server 包内基础设施
│   ├── migrations/
│   ├── scripts/            # dev.sh、air
│   └── go.mod
├── web/                    # React
├── apps/shell/             # 薄壳
├── deployments/
│   └── docker-compose.yml
├── scripts/                # 仓库级辅助（launchd、dump 等）
└── README.md
```

---

## 9. 关键流程

### 9.1 剪贴板收藏

```
剪贴板 → 壳快捷键 → POST /api/favorites/capture
  → ExtractURLs → DetectSource → EnrichMeta（可降级）
  → INSERT wb_favorite（deleted_at=0）
  → 通知标题
```

### 9.2 今日总览

```
GET /api/dashboard
  → wb_memo：is_todo=1 AND is_done=0 AND deleted_at=0 …
  → wb_favorite：deleted_at=0 ORDER BY id DESC LIMIT N
  → wb_tool_usage：近 7 日 GROUP BY tool ORDER BY count DESC LIMIT 4
```

### 9.3 壳与 API

```
壳启动 → GET /health → 必要时拉起 server → WebView → 注册快捷键
```

---

## 10. 非功能需求

| 项 | 要求 |
|----|------|
| 性能 | 本机 API（除 capture 外网）宜快；capture 超时默认 8s |
| 安全 | 绑 `127.0.0.1`；可选 token；日志不打完整 DSN 密码 |
| 备份 | `mysqldump` 脚本 |
| 同步预留 | `updated_at`；迁库改 DSN |
| 可观测 | 请求日志 + traceId；capture 成功/降级计数 |

---

## 11. 分期落地

| Phase | 内容 |
|-------|------|
| 0 | Compose MySQL、`sql/001_init.sql`、config、`/health`、web 路由空壳、`server/scripts/dev.sh` |
| 1 | 备忘 CRUD + 标签 + dashboard todos |
| 2 | favorites capture + 列表筛选 + dashboard 最近收藏 |
| 3 | 四工具 + `wb_tool_usage` + 今日常用 |
| 4 | 薄壳：托盘、单实例、快捷键、拉起 API；可选 launchd |
| 5 | 设置页、通知打磨、打包清单（走 `deploy-go-live.mdc`） |

正式实现前按 **workflow-brainstorming**：**ABC** — A 改计划 / B 执行 / C 不实现。

---

## 12. 风险与对策

| 风险 | 对策 |
|------|------|
| 平台页反爬 / 无 og | 降级存 URL；允许手改标题 |
| 双进程体验碎 | 壳自动拉起；登录项脚本 |
| 端口冲突 | 配置可改；启动报错明确 |
| 前端双份构建 | 只构建一份；server 托管；壳 load URL |

---

## 13. 明确不做（YAGNI）

- 账号 / 多租户 / 管理端  
- 微信抖音官方深度对接  
- 协同、加密笔记  
- v1 云同步协议  
- 移动端 App  

---

## 14. 已确认决策摘要

| 项 | 决策 |
|----|------|
| 形态 | 桌面；托盘 + 快捷键 |
| 首页 | 今日总览 |
| 收藏入库 | 剪贴板快捷键 / 半自动 |
| 存储 | MySQL；开发本机 → 可迁 NAS/云 |
| 架构 | **常驻 Go API + 薄壳** |
| ORM / 规范 | GORM；`wb_*`；游标分页；`docs/change` |
| v1 范围 | 今日 + 备忘 + 收藏 + 工具 + 托盘快捷键 |

---

## 15. 下一步

1. **ABC**：A 改 `plan.md` / B 按 Task 执行 / C 不实现  
2. 本地执行 `sql/001_init.sql`（须用户确认后由助手执行）
