# 今日总览时钟月历 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 在今日总览页增加通栏时钟 + 本月只读月历卡片。

**Architecture:** 新建 `DashClockCalendar` 客户端组件（`useState` + `useEffect` 每秒刷新），嵌入 `Dashboard.tsx`；样式写入 `App.css`，对齐现有 panel / accent 主题。

**Tech Stack:** React + TypeScript，本地 `Date`，无新依赖。

---

### Task 1: DashClockCalendar 组件

**Files:**
- Create: `web/src/components/DashClockCalendar.tsx`

**Steps:**
1. 实现 `now` 状态，挂载时 `setInterval(1000)`，卸载清理
2. 左侧渲染时间与日期文案（`zh-CN`）
3. 右侧生成当月日历格（周一为一周起点），标记 `today` / `muted`（邻月）
4. 根节点 `section.panel.dash-clock`

### Task 2: 接入 Dashboard

**Files:**
- Modify: `web/src/pages/Dashboard.tsx`

**Steps:**
1. import 组件
2. 放在 page-head 与 dash-grid 之间

### Task 3: 样式

**Files:**
- Modify: `web/src/App.css`

**Steps:**
1. `.dash-clock` 左右分栏（窄屏纵向堆叠）
2. 时钟大号等宽；月历 7 列网格、今日圆点/底色用 `--accent`

### Task 4: 构建验证

**Steps:**
1. `./scripts/build-web.sh`
2. 确认无 TS 错误
