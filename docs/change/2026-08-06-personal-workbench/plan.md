# 个人工作台（Workbench）v1 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 落地个人工作台 v1：常驻 Go API（`server/`）+ React Web（`web/`）+ 薄桌面壳（`apps/shell/`），覆盖今日总览、备忘、链接收藏 capture、四工具、托盘/快捷键。

**Architecture:** 方案 3 — `workbench-server` 常驻本机（Gin + GORM + MySQL `wb_*`），托管/代理前端；薄壳只做托盘、快捷键、剪贴板与健康检查拉起；业务一律 HTTP `/api`。

**Tech Stack:** Go 1.22+ · Gin · GORM · MySQL 8 · React + TypeScript + Vite · Wails（薄壳）· Docker Compose

**Spec:** `docs/change/2026-08-06-personal-workbench/design.md`  
**SQL:** `docs/change/2026-08-06-personal-workbench/sql/001_init.sql`  
**Rules:** `.cursor/rules/{workspace,database,server,web,shell,workflow-brainstorming,deploy-go-live}.mdc`

**约定速查：**
- 模块路径：`workbench/server`（`server/go.mod`）
- 默认监听：`127.0.0.1:7520`
- 软删：`deleted_at` bigint，`0`=未删；DAO 必须 `Unscoped()` + `deleted_at = 0`
- 列表：`cursor` + `{ list, hasMore }`，服务端固定 `ListLimit=30`
- JSON 只回业务字段；错误码分场景登记

**禁止：** 账号体系、管理端、壳内写 SQL/解析、`page`/`pageSize`/`total`、字段名 `tool_key`、在仓库根散落 `cmd/`+`internal/` Go 业务代码。

---

## Task 1: 仓库骨架 + Docker MySQL + README

**Files:**
- Create: `deployments/docker-compose.yml`
- Create: `README.md`
- Create: `.gitignore`
- Create: `server/go.mod`（先占位，Task 2 补全）

**Step 1: 写 docker-compose**

```yaml
# deployments/docker-compose.yml
services:
  mysql:
    image: mysql:8.0
    container_name: workbench-mysql
    ports:
      - "3306:3306"
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: workbench
      MYSQL_USER: workbench
      MYSQL_PASSWORD: workbench
    command: ["--character-set-server=utf8mb4", "--collation-server=utf8mb4_unicode_ci"]
    volumes:
      - workbench_mysql_data:/var/lib/mysql
volumes:
  workbench_mysql_data:
```

**Step 2: 写根 README**

说明：起 MySQL、执行 `sql/001_init.sql`（须用户确认）、`cd server && ./scripts/dev.sh`、`cd web && npm run dev`、默认端口 7520。

**Step 3: .gitignore**

忽略：`node_modules/`、`web/dist/`、`server/tmp/`、`*.exe`、`.DS_Store`、本地 `config.yaml`（保留 `config.example.yaml`）、IDE 杂项。

**Step 4: 启动 MySQL（需 Docker）**

```bash
cd /Users/user/go/src/ai/workbench && docker compose -f deployments/docker-compose.yml up -d
docker exec workbench-mysql mysqladmin ping -h127.0.0.1 -uroot -proot --silent && echo OK
```

Expected: `OK`

**Step 5: Commit**

```bash
git add deployments/docker-compose.yml README.md .gitignore
git commit -m "chore: add MySQL compose and repo skeleton"
```

---

## Task 2: server 配置、响应包、错误码、分页、DB 连接、/health

**Files:**
- Create: `server/go.mod`
- Create: `server/config.example.yaml`
- Create: `server/internal/config/config.go`
- Create: `server/util/response/response.go`
- Create: `server/util/errors/error_code.go`
- Create: `server/util/logger/logger.go`
- Create: `server/internal/paging/paging.go`
- Create: `server/internal/paging/paging_test.go`
- Create: `server/internal/database/database.go`
- Create: `server/middleware/request_id.go`
- Create: `server/route/router.go`
- Create: `server/main.go`
- Create: `server/scripts/dev.sh`
- Create: `server/.air.toml`

**Step 1: 写分页测试（先失败）**

```go
// server/internal/paging/paging_test.go
package paging

import "testing"

func TestHasMore(t *testing.T) {
	if !HasMore(ListLimit) {
		t.Fatal("full page should hasMore")
	}
	if HasMore(ListLimit - 1) {
		t.Fatal("partial page should not hasMore")
	}
}
```

**Step 2: 跑测试确认失败**

```bash
cd server && go test ./internal/paging/ -v
```

Expected: FAIL（包不存在或符号未定义）

**Step 3: 实现 paging**

```go
package paging

const ListLimit = 30

func HasMore(n int) bool { return n >= ListLimit }
```

再跑测试 → PASS。

**Step 4: go.mod 与依赖**

```bash
cd server
go mod init workbench/server
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/mysql gopkg.in/yaml.v3 github.com/google/uuid
```

**Step 5: config**

- 加载顺序：`WORKBENCH_CONFIG` 路径 → `./config.yaml` → `~/.workbench/config.yaml`
- 结构含 `server.host/port`、`mysql.dsn`、`capture.timeout_sec/user_agent`、可选 `auth.token`
- `config.example.yaml` 与 design §6.2 一致

**Step 6: errors + response + logger**

- 错误码分段：通用 400/404/500；memo 100xx；favorite 110xx；tool 120xx；settings 130xx
- `response.OK(c, data)` / `response.Error(c, code, msg)` / `LogError`（打 traceId）
- 统一 JSON：`{ "code": 0, "message": "ok", "data": ... }`（失败 code≠0）

**Step 7: database.Init**

GORM 连 MySQL；日志勿打印完整 DSN 密码。

**Step 8: main + router**

- `GET /health` → `{ "status": "ok" }`（可不包在 code 信封内，便于壳探测；或两者都支持）
- `GET /api/version` → `{ "version": "0.1.0" }`
- middleware：Request-ID（生成或透传 `X-Request-ID`）

**Step 9: air / dev.sh**

`server/scripts/dev.sh` 启动 air，二进制输出 `server/tmp/workbench-server`，监听配置端口。

**Step 10: 手工验活**

```bash
cd server && cp config.example.yaml config.yaml
# 确认 DSN 指向 compose
./scripts/dev.sh   # block_until 后台
curl -s http://127.0.0.1:7520/health
```

Expected: 含 `ok`

**Step 11: Commit**

```bash
git add server/
git commit -m "feat(server): bootstrap config, health, paging, response"
```

---

## Task 3: 执行初始化 SQL（须用户确认）

**Files:**
- Use: `docs/change/2026-08-06-personal-workbench/sql/001_init.sql`
- Create: `server/migrations/001_init.sql`（从 change 目录复制一份，便于 server 自包含）

**Step 1: 向用户列出将执行的 SQL 文件，等待「确认」**

未确认前**禁止**执行。

**Step 2: 用户确认后执行**

```bash
docker exec -i workbench-mysql mysql -uworkbench -pworkbench workbench \
  < docs/change/2026-08-06-personal-workbench/sql/001_init.sql
docker exec workbench-mysql mysql -uworkbench -pworkbench workbench -e "SHOW TABLES;"
```

Expected: `wb_memo` `wb_tag` `wb_memo_tag` `wb_favorite` `wb_tool_usage`

**Step 3: Commit 复制的 migrations**

```bash
git add server/migrations/001_init.sql
git commit -m "chore(server): vendor init migration"
```

---

## Task 4: Model + Memo DAO/Service/API（CRUD + 游标列表）

**Files:**
- Create: `server/model/memo.go`、`tag.go`、`memo_tag.go`
- Create: `server/dao/memo.go`、`tag.go`
- Create: `server/service/memo.go`
- Create: `server/api/request/memo.go`、`common.go`（`CursorReq`、`IDUriReq`）
- Create: `server/api/bind/bind.go`
- Create: `server/api/memo.go`
- Create: `server/dao/memo_test.go`（可用 sqlite 或跳过集成；优先纯函数/软删条件单测若可抽）
- Modify: `server/route/router.go`

**Step 1: Model**

```go
type Memo struct {
	ID         int64      `gorm:"primaryKey" json:"id"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	IsTodo     int8       `json:"isTodo"`
	IsDone     int8       `json:"isDone"`
	IsPinned   int8       `json:"isPinned"`
	ArchivedAt *time.Time `json:"archivedAt,omitempty"`
	DeletedAt  int64      `json:"-"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	Tags       []Tag      `gorm:"many2many:wb_memo_tag;" json:"tags,omitempty"`
}
func (Memo) TableName() string { return "wb_memo" }
```

Tag / MemoTag 同理；`deleted_at` 不走 GORM 内置 DeletedAt。

**Step 2: DAO 列表（必须）**

```go
db := database.DB().Unscoped().Model(&model.Memo{}).Where("deleted_at = 0")
if cursor > 0 {
	db = db.Where("id < ?", cursor)
}
err := db.Order("id DESC").Limit(paging.ListLimit).Find(&rows).Error
```

软删：`Updates(map[string]any{"deleted_at": time.Now().Unix()})`。

**Step 3: Request**

- `MemoListReq` 嵌入 `CursorReq`
- `MemoCreateReq` / `MemoUpdateReq`：title、body、isTodo、isDone、isPinned、tagNames
- 禁止 handler 内手写 Query 解析

**Step 4: 路由**

| 方法 | 路径 |
|------|------|
| GET | `/api/memos` |
| POST | `/api/memos` |
| GET | `/api/memos/:id` |
| PATCH | `/api/memos/:id` |
| DELETE | `/api/memos/:id` |
| GET | `/api/memos/search?q=` |

搜索 v1：`LIKE %q%` 于 title/body（FULLTEXT 可后续）。

**Step 5: 错误码**

如 `CodeMemoNotFound`、`CodeMemoCreateFailed`、`CodeMemoListFailed` 等，写入 `error_code.go`。

**Step 6: curl 验收**

```bash
curl -s -X POST http://127.0.0.1:7520/api/memos -H 'Content-Type: application/json' \
  -d '{"title":"t1","body":"hello","isTodo":1}'
curl -s 'http://127.0.0.1:7520/api/memos'
```

Expected: `code=0`，list 含一条，`hasMore=false`

**Step 7: Commit**

```bash
git commit -am "feat(server): memo CRUD with cursor list"
```

---

## Task 5: Dashboard（todos）+ Web 空壳路由

**Files:**
- Create: `server/service/dashboard.go`、`server/api/dashboard.go`
- Modify: `server/route/router.go`
- Create: `web/package.json`、Vite React-TS 工程文件
- Create: `web/src/api/client.ts`、`web/src/pages/{Dashboard,Memos,Favorites,Tools,Settings}.tsx`
- Create: `web/src/App.tsx`、`web/vite.config.ts`（proxy `/api`、`/health` → 7520）

**Step 1: GET /api/dashboard**

返回：

```json
{
  "todos": [],
  "recentFavorites": [],
  "frequentTools": []
}
```

todos：`is_todo=1 AND is_done=0 AND deleted_at=0`，置顶优先，limit 10。  
favorites/tools 本期可空数组，后续 Task 填充。

**Step 2: 初始化 web**

```bash
cd /Users/user/go/src/ai/workbench
npm create vite@latest web -- --template react-ts
cd web && npm i && npm i react-router-dom
```

**Step 3: 路由与壳布局**

侧栏：今日 / 备忘 / 收藏 / 工具 / 设置。  
Dashboard 页调用 `/api/dashboard`，展示 todos；loading/空/错误三态齐全。

**Step 4: vite proxy**

```ts
server: { proxy: { '/api': 'http://127.0.0.1:7520', '/health': 'http://127.0.0.1:7520' } }
```

**Step 5: 验收**

浏览器打开 Vite 页，今日页能看到刚创建的待办。

**Step 6: Commit**

```bash
git add server/ web/
git commit -m "feat: dashboard todos API and web app shell"
```

---

## Task 6: Web 备忘页（列表 + 编辑）

**Files:**
- Create: `web/src/api/memo.ts`
- Modify: `web/src/pages/Memos.tsx`（及可选 `MemoEditor.tsx`）

**Step 1: API 封装**

列表：`cursor`；加载更多用末条 `id`；状态禁止 `page`/`total`。

**Step 2: UI**

- 左列表右编辑（或上下）
- 新建 / 保存 / 软删 / 勾选完成（待办）
- 标签：逗号分隔或简单 chip，提交 `tagNames: string[]`

**Step 3: 验收**

创建、编辑、删除、刷新仍在；完成待办后今日 todos 减少。

**Step 4: Commit**

```bash
git commit -am "feat(web): memo list and editor"
```

---

## Task 7: Favorite 模型 + URL 提取/来源识别（纯函数 TDD）

**Files:**
- Create: `server/model/favorite.go`
- Create: `server/util/capture/extract.go`、`source.go`
- Create: `server/util/capture/extract_test.go`、`source_test.go`

**Step 1: 写失败测试**

```go
func TestExtractURLs(t *testing.T) {
	raw := "看这个 https://v.douyin.com/abc123/ 不错"
	urls := ExtractURLs(raw)
	if len(urls) != 1 || urls[0] != "https://v.douyin.com/abc123/" {
		t.Fatalf("got %#v", urls)
	}
}

func TestDetectSource(t *testing.T) {
	if DetectSource("https://v.douyin.com/x", "") != "douyin" {
		t.Fatal()
	}
	if DetectSource("https://mp.weixin.qq.com/s/x", "") != "wechat" {
		t.Fatal()
	}
	if DetectSource("https://example.com", "") != "web" {
		t.Fatal()
	}
}
```

**Step 2: 实现至 PASS**

来源规则（v1）：
- host 含 `douyin.com` / `iesdouyin.com` → `douyin`
- host 含 `weixin.qq.com` / `qq.com` 且 path 像公众号 → `wechat`（可简化：`mp.weixin.qq.com`）
- 有 http(s) URL → `web`
- 否则 `unknown`

**Step 3: Commit**

```bash
git commit -am "feat(server): favorite URL extract and source detect"
```

---

## Task 8: OG 拉取 + Capture Service/API + 列表

**Files:**
- Create: `server/util/capture/og.go`
- Create: `server/dao/favorite.go`
- Create: `server/service/favorite.go`
- Create: `server/api/request/favorite.go`
- Create: `server/api/favorite.go`
- Modify: `server/route/router.go`、`server/service/dashboard.go`
- Modify: `server/internal/config`（timeout、UA 已存在则接上）

**Step 1: EnrichMeta**

- HTTP GET（超时 `capture.timeout_sec`，默认 8），解析 `og:title`、`og:image`、`<title>`
- 失败降级：title 用 host 或截断 raw；不返回 5xx，仍入库

**Step 2: Capture**

`POST /api/favorites/capture` body `FavoriteCaptureReq{ Raw string }`  
流程：ExtractURLs → 取第一 URL（无则 url 空、source unknown）→ DetectSource → EnrichMeta → Insert

**Step 3: 列表 / 更新 / 软删**

- `GET /api/favorites?cursor=&source=&q=`
- `POST /api/favorites` 手动创建
- `PATCH|DELETE /api/favorites/:id`

**Step 4: Dashboard**

`recentFavorites`：最近 10 条 `deleted_at=0`。

**Step 5: curl**

```bash
curl -s -X POST http://127.0.0.1:7520/api/favorites/capture \
  -H 'Content-Type: application/json' \
  -d '{"raw":"https://example.com"}'
```

Expected: `code=0`，有 title（可为 example.com）

**Step 6: Commit**

```bash
git commit -am "feat(server): favorite capture, list, dashboard recent"
```

---

## Task 9: Web 收藏页

**Files:**
- Create: `web/src/api/favorite.ts`
- Modify: `web/src/pages/Favorites.tsx`、`Dashboard.tsx`

**Step 1:** 列表游标、来源筛选、搜索、打开原链、改备注/标题、删除；手动粘贴 raw 调用 capture。

**Step 2:** 今日页展示最近收藏。

**Step 3: Commit**

```bash
git commit -am "feat(web): favorites page and dashboard recent"
```

---

## Task 10: 四工具 API + usage 统计

**Files:**
- Create: `server/model/tool_usage.go`
- Create: `server/dao/tool_usage.go`
- Create: `server/service/tool.go`
- Create: `server/api/request/tool.go`
- Create: `server/api/tool.go`
- Create: `server/service/tool_json_test.go` 等（JSON/Base64 纯函数单测）
- Modify: `server/route/router.go`、`dashboard.go`

**Step 1: 单测 JSON 格式化**

非法 JSON → 专用错误码 `CodeToolJSONInvalid`；合法 → 缩进格式化 / 压缩按 req.mode。

**Step 2: 实现**

| 路径 | 行为 |
|------|------|
| `POST /api/tools/json` | format / minify / validate |
| `POST /api/tools/timestamp` | unix ↔ 日期字符串 |
| `POST /api/tools/base64` | encode / decode |
| `POST /api/tools/uuid` | 生成 UUID v4 |

每次成功调用 `INSERT wb_tool_usage(tool, used_at)`，`tool` 为 `json|timestamp|base64|uuid`。

**Step 3: Dashboard frequentTools**

近 7 日 `GROUP BY tool ORDER BY cnt DESC LIMIT 4`。

**Step 4: Commit**

```bash
git commit -am "feat(server): tools APIs and usage for dashboard"
```

---

## Task 11: Web 工具页 + 设置页测库

**Files:**
- Create: `web/src/api/tool.ts`、`settings.ts`
- Modify: `web/src/pages/Tools.tsx`、`Settings.tsx`
- Create: `server/api/settings.go`（`POST /api/settings/test-db`）

**Step 1: Tools UI** — 四个面板；调用后刷新今日常用（或依赖 dashboard 重载）。

**Step 2: Settings** — 展示快捷键说明（文案）；「测试数据库」调 test-db；关于版本调 `/api/version`。

**Step 3: Commit**

```bash
git commit -am "feat(web): tools and settings test-db"
```

---

## Task 12: Server 托管静态前端（生产形态）

**Files:**
- Modify: `server/route/router.go`（或 `main.go`）
- Modify: `web/vite.config.ts`（`base: '/'`）
- Create: `scripts/build-web.sh`

**Step 1: build-web.sh**

```bash
cd web && npm run build
rm -rf ../server/static && mkdir -p ../server/static && cp -R dist/* ../server/static/
```

**Step 2: Gin 托管 `server/static`，SPA fallback `index.html`；`/api` 与 `/health` 优先。**

**Step 3: 验收**

只开 server，浏览器打开 `http://127.0.0.1:7520/` 可用。

**Step 4: Commit**

```bash
git commit -am "feat(server): serve web static for single-port use"
```

---

## Task 13: 薄壳 apps/shell（Wails）

**Files:**
- Create: `apps/shell/` Wails 工程（或最小 WebView 壳；优先 Wails）
- Create: `apps/shell` 内：托盘、单实例、热键、health 探测与拉起 server
- Modify: README 壳启动说明

**Step 1: 初始化壳工程**，WebView 加载 `http://127.0.0.1:7520`（可配置）。

**Step 2: 启动逻辑**

1. `GET /health`  
2. 失败则 `exec` 启动 `workbench-server`（路径可配置），轮询至 ready 或超时提示  
3. 注册全局快捷键：显隐窗口；剪贴板 → `POST /api/favorites/capture`  
4. 托盘：打开、capture、退出  

**Step 3: 禁止**在壳内写解析/SQL。

**Step 4: 手工验收**快捷键 capture 与显隐。

**Step 5: Commit**

```bash
git add apps/shell/
git commit -m "feat(shell): tray, hotkeys, health bootstrap"
```

---

## Task 14: 打磨与收尾文档

**Files:**
- Modify: `README.md`（完整开发/运行说明）
- Modify: `docs/change/2026-08-06-personal-workbench/README.md`、`design.md` 状态 → 实现中/已完成
- Create: `scripts/mysqldump-workbench.sh`（可选）
- Create: `scripts/install-launchd-example.plist`（可选，不默认安装）

**Step 1:** 空态/错误文案走查；capture 超时降级可感知。

**Step 2:** 更新 change README：设计/计划/SQL 链接与当前进度。

**Step 3: Commit**

```bash
git commit -am "docs: finalize v1 runbook and change status"
```

**Step 4:** 若用户要求上线/打包 → 走 **`deploy-go-live.mdc`** 列清单，**勿直接打包**。

---

## 执行顺序与检查点

| 检查点 | 完成 Task | 可演示 |
|--------|-----------|--------|
| CP0 | 1–3 | MySQL + `/health` |
| CP1 | 4–6 | 备忘 + 今日待办（浏览器） |
| CP2 | 7–9 | 收藏 capture + 列表 |
| CP3 | 10–12 | 工具 + 单端口静态站 |
| CP4 | 13–14 | 壳快捷键闭环 |

每完成一个检查点可暂停请用户点验，再继续（executing-plans 批次节奏）。

---

## ABC（实现时）

按 `.cursor/rules/workflow-brainstorming.mdc`：

- **A**：改方案/计划 → 再 ABC  
- **B**：本 session 用 **executing-plans** 按 Task 执行（权限主动 `all`，SQL 仍须确认）  
- **C**：不实现
