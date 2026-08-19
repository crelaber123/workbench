# 今日总览最近备忘 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Dashboard 增加 `recentMemos`，点击跳转 `/memos?id=` 并在备忘页选中预览；待办深链统一。

**Architecture:** DAO 按 `updated_at` 取最近备忘 → Dashboard JSON；前端总览面板深链；Memos 读 `useSearchParams` 选中/补拉。

**Tech Stack:** Go DAO/service、React Router、现有 Memo API。

---

### Task 1: DAO + Dashboard API

**Files:**
- Modify: `server/dao/memo.go`
- Modify: `server/service/dashboard.go`

**Steps:**
1. 新增 `ListRecentMemos(userID int64, limit int)`：`deleted_at=0`、`user_id`、`ORDER BY updated_at DESC, id DESC`、`Limit`。
2. `Dashboard` 增加 `RecentMemos []model.Memo \`json:"recentMemos"\``；`GetDashboard` 取 10 条，nil → `[]`。
3. 编译：`cd server && go build -o /dev/null .`

### Task 2: 前端类型 + 总览面板

**Files:**
- Modify: `web/src/api/memo.ts`
- Modify: `web/src/pages/Dashboard.tsx`

**Steps:**
1. `Dashboard` 类型加 `recentMemos: Memo[]`（或可选默认空数组）。
2. `dash-grid` 增加「最近备忘」面板：`Link to=/memos?id=`；空态链备忘页。
3. 「待办」条目改为 `/memos?id=${t.id}`。

### Task 3: 备忘页深链选中

**Files:**
- Modify: `web/src/pages/Memos.tsx`

**Steps:**
1. `useSearchParams` 读 `id`。
2. 有有效 id 时：`folderFilter=all`、关搜索/新建、`editing=false`，列表含则 `selectMemo`；否则 `getMemo` 插入列表再选中。
3. 处理完可 `setSearchParams` 清 id（可选，避免反复触发）；或依赖 effect 只在 id 变化时跑。

### Task 4: 构建验证

**Steps:**
1. `./scripts/build-web.sh`
2. 若 API 未热重载：确保 server 已加载新 dashboard 字段（air/dev）。
3. 冒烟：`/api/dashboard` 含 `recentMemos`。
