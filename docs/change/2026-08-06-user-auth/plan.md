# 账号登录与用户隔离 — 执行计划

> **For agent:** 本 session 按批次实现；SQL 须用户确认后再执行。

**Goal:** 登录鉴权 + 按 `user_id` 隔离数据；管理员开户。

**Architecture:** JWT Bearer；`wb_user`；业务表 `user_id`；壳用 `auth.token` / `WORKBENCH_TOKEN`。

## 批次

1. SQL + model/DAO/middleware/auth API + 业务 scoping（已完成）
2. Web 登录 / client / Settings 用户管理 / prefs 按用户（已完成）
3. 壳 capture 带 token（已完成）
4. 用户确认后执行 `sql/001_user_auth.sql`；冒烟登录 admin / 第二用户空数据

## 验证

- `admin` / `admin123` 登录可见旧数据
- 新建用户登录后备忘/收藏为空
- 无 token 调业务 API → 401
- 壳 capture：配置 `auth.token` 后成功
