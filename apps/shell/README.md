# Workbench Shell（桌面端）

原生 **WebView** 窗口加载 `http://127.0.0.1:7520`；启动时探测/拉起 `workbench-server`。

**不在壳内写 SQL 或链接解析。**

## 应用图标

源文件：`apps/shell/assets/icon.svg`  
生成：`python3 scripts/gen-app-icons.py` → PNG / `icon.ico` / `icon.icns`

跨平台启动时自动应用：

| 平台 | 资源 | 方式 |
|------|------|------|
| macOS | `icon-512.png` / `icon.icns` | Dock 图标（运行时） |
| Windows | `icon.ico` | 窗口图标 |
| Linux | `icon-256.png` | GTK 窗口图标 |
| Web | `favicon.svg` / `app-icon-*.png` | 浏览器标签 |

## 运行

```bash
./scripts/build-web.sh
cd server && go build -o ./tmp/workbench-server .

cd apps/shell
CGO_ENABLED=1 go build -o ./workbench-shell .
WORKBENCH_SERVER_BIN="$(pwd)/../../server/tmp/workbench-server" ./workbench-shell
```

```bash
./workbench-shell capture   # 剪贴板 → 收藏
```

| 变量 | 说明 |
|------|------|
| `WORKBENCH_URL` | 默认 `http://127.0.0.1:7520` |
| `WORKBENCH_SERVER_BIN` | server 二进制路径 |
