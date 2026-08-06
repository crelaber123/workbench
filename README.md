# Workbench — 个人工作台

常驻 Go API（`server/`）+ React Web（`web/`）+ 薄桌面壳（`apps/shell/`）。

设计与计划：`docs/change/2026-08-06-personal-workbench/`

## 依赖

- Go 1.22+
- Node 20+
- MySQL 8（本机或 Docker）

## 启动 MySQL

**Docker（推荐，需已安装 Docker）：**

```bash
docker compose -f deployments/docker-compose.yml up -d
```

**本机 MySQL：** 自行启动 `mysqld` 后创建库与用户：

```sql
CREATE DATABASE IF NOT EXISTS workbench DEFAULT CHARSET utf8mb4;
CREATE USER IF NOT EXISTS 'workbench'@'localhost' IDENTIFIED BY 'workbench';
GRANT ALL ON workbench.* TO 'workbench'@'localhost';
FLUSH PRIVILEGES;
```

初始化表结构（**须确认后再执行**）：

```bash
mysql -uworkbench -pworkbench workbench < docs/change/2026-08-06-personal-workbench/sql/001_init.sql
```

## 启动 API

```bash
cd server
cp config.example.yaml config.yaml   # 按需改 DSN
./scripts/dev.sh                     # air 热重载，默认 :7520
```

探活：`curl -s http://127.0.0.1:7520/health`

## 启动 Web（开发）

```bash
cd web && npm i && npm run dev
```

Vite 将 `/api`、`/health` 代理到 `7520`。

## 默认端口

| 服务 | 地址 |
|------|------|
| API + 静态前端（生产形态） | `http://127.0.0.1:7520` |
| Vite 开发 | 见 `npm run dev` 输出 |
