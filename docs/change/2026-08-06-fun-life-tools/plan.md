# 娱乐 / 生活工具 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 新增娱乐 8 个 + 生活 8 个本地工具，接入现有工具集分组 UI。

**Architecture:** Go service 纯计算 + gin `/api/tools/{key}`；React `Tools.tsx` 增加 `fun` / `daily` 分组面板。无库表变更。

**Tech Stack:** Go、Gin、React、TypeScript

---

### Task 1: 错误码与请求体

**Files:**
- Modify: `server/util/errors/error_code.go`
- Modify: `server/api/request/tool.go`

**Steps:**
1. 增加 `CodeToolFunInvalid = 12013`、`CodeToolDailyInvalid = 12014` 及文案。
2. 为 16 个工具补充 `XxxReq` 结构体（字段见 design）。

### Task 2: 娱乐 service + 测试

**Files:**
- Create: `server/service/tool_fun.go`
- Create: `server/service/tool_fun_test.go`

**Steps:**
1. 实现 Dice / Coin / PickName / RPS / NumberGuess / MemoryDeal / Fortune / IdiomChain。
2. 单元测试覆盖非法参数与关键成功路径（不依赖 DB 时允许 usage 写入失败忽略或 userID=0）。
3. `go test ./service -count=1 -run 'Fun|Dice|Coin|BMI|Mortgage|Kinship'`

### Task 3: 生活 service + 测试

**Files:**
- Create: `server/service/tool_daily.go`
- Create: `server/service/tool_daily_test.go`

**Steps:**
1. 实现 BMI / Mortgage / Countdown / AgeZodiac / WorldClock / TipSplit / Water / Kinship。
2. 单测 BMI 边界、房贷月供粗算、称呼简单链。

### Task 4: API handlers + 路由

**Files:**
- Modify: `server/api/tool.go`
- Modify: `server/route/router.go`

**Steps:**
1. 注册 16 个 handler。
2. `go build ./...`

### Task 5: 前端 API 与 Tools 页

**Files:**
- Modify: `web/src/api/tool.ts`
- Modify: `web/src/pages/Tools.tsx`

**Steps:**
1. 增加 run* 与 TOOL_LABEL；GROUPS 增加娱乐/生活。
2. 各工具面板（翻牌、猜数字、饮水计时用前端状态）。
3. `cd web && npm run build`

### Task 6: 构建交付

**Steps:**
1. 重启或热更 server；`./scripts/build-web.sh`
2. 登录后对若干工具 curl 冒烟。
