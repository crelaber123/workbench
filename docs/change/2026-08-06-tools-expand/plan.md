# 工具集扩展 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 扩展工具页至 16 个常用工具（开发/文本/效率/转换），分组 UI，全部经 Go API 并记 usage。

**Architecture:** 沿用 `POST /api/tools/{name}` + `dao.RecordToolUsage`；service 按工具实现纯函数；Web `/tools` 一级分组 Tab + 二级工具切换；番茄钟计时在前端，API 只发配置并记 usage。

**Tech Stack:** Go（goldmark、go-qrcode）、Gin、React+TS、既有 `apiSend`

**Note:** 用户要求本 session 直接实现且无需逐步确认；不强制 git commit（未要求提交）。

---

### Task 1: 错误码 + 请求体 + 文本类 service/API

**Files:**
- Modify: `server/util/errors/error_code.go`
- Modify: `server/api/request/tool.go`
- Create: `server/service/tool_text.go`
- Modify: `server/api/tool.go`
- Modify: `server/route/router.go`
- Test: `server/service/tool_text_test.go`

**Steps:**
1. 新增错误码：`12005` text/url 无效、`12006` regex 无效、`12007` unit、`12008` color、`12009` password、`12010` hash、`12011` qr、`12012` lottery（及文案）。
2. 新增 Req：`ToolTextStatReq`、`ToolTextCaseReq`、`ToolURLCodecReq`、`ToolMarkdownReq`。
3. 实现 `ProcessTextStat` / `ProcessTextCase` / `ProcessURLCodec` / `ProcessMarkdown`，成功后 `RecordToolUsage`。
4. Handler + 路由：`/tools/textstat` `/tools/textcase` `/tools/urlcodec` `/tools/markdown`。
5. 单测：textcase upper、url encode、非法 markdown 不 panic；`go test ./service/ -count=1`。

### Task 2: 效率类 + 转换类 service/API

**Files:**
- Create: `server/service/tool_life.go`、`server/service/tool_convert.go`
- Modify: `server/api/request/tool.go`、`server/api/tool.go`、`server/route/router.go`
- Test: `server/service/tool_life_test.go`、`server/service/tool_convert_test.go`

**Steps:**
1. `go get github.com/yuin/goldmark github.com/skip2/go-qrcode`（markdown 若未在 Task1 引入则此处补）。
2. 实现 pomodoro（返回 workSec=1500 breakSec=300）、lottery、unitconv、color、qrcode、hash、password、regex。
3. 路由全部挂上；关键路径单测；`go test ./service/ -count=1`；确认 `/health` 仍 ok（air 热更或手动）。

### Task 3: 前端 API + 工具页分组 UI + Dashboard 标签

**Files:**
- Modify: `web/src/api/tool.ts`
- Modify: `web/src/pages/Tools.tsx`
- Modify: `web/src/pages/Dashboard.tsx`
- Modify: `web/src/App.css`（分组 Tab 样式如需）

**Steps:**
1. 封装全部新工具 `apiSend`。
2. Tools 页：一级四组、二级工具、各面板表单与结果；错误态完整。
3. `TOOL_LABEL` 补全；链接可带 `?tool=` 深链（可选，有则做）。
4. `cd web && npm run build` 通过；必要时 `./scripts/build-web.sh` 同步 static。

### Task 4: 冒烟验证

**Steps:**
1. 对若干新接口 curl POST 成功且 `code=0`。
2. 确认 `wb_tool_usage` 可写入（若 DB 可用）。
3. 标记完成。
