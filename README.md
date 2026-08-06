# Workbench — 个人工作台

常驻 Go API（`server/`）+ React Web（`web/`）+ 薄壳（`apps/shell/`）。

设计与计划：`docs/change/2026-08-06-personal-workbench/`

## 依赖

- Go 1.22+
- Node 20+
- MySQL 8（Docker 或本机；开发可用 `scripts/dev-mysql.sh` 起用户态实例）

## 快速开始

### 1. MySQL

**Docker：**

```bash
docker compose -f deployments/docker-compose.yml up -d
```

**本机用户态（无需 sudo）：**

```bash
./scripts/dev-mysql.sh   # 后台跑也可：nohup ./scripts/dev-mysql.sh &
# 首次建库用户后执行（已确认过可直接用）：
mysql -uworkbench -pworkbench -h127.0.0.1 workbench < docs/change/2026-08-06-personal-workbench/sql/001_init.sql
```

### 2. API

```bash
cd server
cp -n config.example.yaml config.yaml
./scripts/dev.sh          # 或 go build -o ./tmp/workbench-server . && ./tmp/workbench-server
```

探活：`curl -s http://127.0.0.1:7520/health`

### 3. Web 开发

```bash
cd web && npm i && npm run dev
```

### 4. 单端口（API 托管静态资源）

```bash
chmod +x scripts/build-web.sh && ./scripts/build-web.sh
cd server && ./tmp/workbench-server
# 打开 http://127.0.0.1:7520/
```

### 5. 薄壳

```bash
cd apps/shell && go build -o workbench-shell .
./workbench-shell              # 拉起 server + 打开浏览器
./workbench-shell capture      # 剪贴板 → 收藏
```

## 默认端口

| 服务 | 地址 |
|------|------|
| API + 静态前端 | `http://127.0.0.1:7520` |
| Vite 开发 | `npm run dev` 输出 |

## 模块

| 目录 | 说明 |
|------|------|
| `server/` | Go API（Gin + GORM） |
| `web/` | React + Vite |
| `apps/shell/` | 探测/拉起/剪贴板 capture |
| `docs/change/` | 设计与执行计划 |
