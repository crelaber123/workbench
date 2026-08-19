# 生活模块 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 落地习惯打卡、无账户记账、纪念日，并接入今日总览。

**Architecture:** Go API（model/dao/service/api）+ React 页；数据按 `user_id` 隔离；金额用分；列表游标分页。

**Tech Stack:** Go/GORM、Gin、React、MySQL 8

**Note:** SQL 须用户确认后执行；本 session 直接实现。默认不另开 chat。

---

### Task 1: SQL + 错误码 + model

- `docs/change/.../sql/001_life_modules.sql` → 同步 `server/migrations/005_life_modules.sql`
- 扩展 `server/util/errors/error_code.go`（15000 habit / 16000 ledger / 17000 anniversary）
- 新增 `server/model/habit.go`、`ledger.go`、`anniversary.go`

### Task 2: DAO + Service + API + Route

- dao/service/api/request 三模块
- 扩展 `GetDashboard`
- `route/router.go` 注册路由

### Task 3: Web

- `api/habit.ts`、`ledger.ts`、`anniversary.ts`；扩展 Dashboard 类型
- 页：`Habits.tsx`、`Ledger.tsx`、`Anniversaries.tsx`
- `App.tsx` 侧栏记账 + 路由；`Dashboard.tsx` 两区块

### Task 4: 确认 SQL → 编译冒烟
