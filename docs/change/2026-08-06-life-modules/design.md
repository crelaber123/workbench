# 生活模块（习惯 · 记账 · 纪念日）

> 日期：2026-08-06  
> 状态：已落地（含 SQL）  
> 变更目录：`docs/change/2026-08-06-life-modules/`

## 目标

为个人工作台补齐生活向能力：

- **习惯**：定义、今日打卡/撤销、连续天数、月历与完成率
- **记账**：无账户；分类 + 流水（金额分）+ 月度汇总；**分类可自定义**（增删改，有流水的分类不可删）
- **纪念日**：一次性/每年重复、提前提醒天数；今日展示临近项

## 信息架构

| 路由 | 职责 |
|------|------|
| `/` 今日 | 今日习惯勾选、临近纪念日；链到管理页 |
| `/habits` | 习惯 CRUD、月历、近 30 日完成率（不占侧栏） |
| `/ledger` | 记一笔、流水、月汇总（侧栏入口） |
| `/anniversaries` | 纪念日 CRUD（不占侧栏） |

提醒 v1：仅今日总览展示，无系统推送。

## 数据模型

均含 `user_id`、`deleted_at`（bigint，0=未删）、时间戳；金额单位：**分**。

### `wb_habit`

| 字段 | 说明 |
|------|------|
| name | 名称 |
| icon | 图标 key（前端映射） |
| freq | 枚举：`daily` / `weekly` |
| weekdays | 位图 Mon=1<<0 … Sun=1<<6；`daily` 时忽略，按每天计 |
| target | 当日目标次数，默认 1 |
| sort / enabled / note | 排序、启用、备注 |

### `wb_habit_log`

| 字段 | 说明 |
|------|------|
| habit_id / day / count | 某日打卡次数；唯一 `(habit_id, day, deleted_at)` |

### `wb_ledger_category`

| 字段 | 说明 |
|------|------|
| kind | `income` / `expense` |
| name / sort | 名称、排序 |

空分类时 service 种子默认收支类目。

### `wb_ledger_entry`

| 字段 | 说明 |
|------|------|
| kind / amount / category_id | 收支、金额（分）、分类 |
| occurred_on | 发生日期 `YYYY-MM-DD` |
| note | 备注 |

### `wb_anniversary`

| 字段 | 说明 |
|------|------|
| title | 标题 |
| event_on | 基准日期（date） |
| cycle | `once` / `yearly` |
| remind_days | 提前提醒天数 |
| note | 备注 |

下次发生日：`once` 用 `event_on`；`yearly` 按月日推到今年或明年。

## API（JWT）

扩展 `GET /api/dashboard`：`habitsToday`、`anniversariesSoon`、`ledgerMonthBrief`。

| 前缀 | 能力 |
|------|------|
| `/api/habits` | CRUD、打卡/撤销、月历、统计 |
| `/api/ledger/categories` | CRUD（有流水不可硬删，软删） |
| `/api/ledger/entries` | CRUD + 游标列表 |
| `/api/ledger/summary?month=YYYY-MM` | 月汇总 |
| `/api/anniversaries` | CRUD + `?soon=1&within=30` 临近 |

## 非目标

账户/转账、银行同步、推送通知、习惯社交、多币种。
