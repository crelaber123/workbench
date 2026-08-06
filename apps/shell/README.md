# Workbench Shell（薄壳）

职责：探测/拉起 `workbench-server`、打开 UI、从剪贴板 capture 收藏。

**不在壳内写 SQL 或链接解析。**

## 用法

```bash
# 确保已构建 server
cd server && go build -o ./tmp/workbench-server .

cd ../apps/shell
go build -o ./workbench-shell .
./workbench-shell                 # 拉起 server（如需要）并打开浏览器
./workbench-shell capture        # 读取剪贴板 → POST /api/favorites/capture
```

环境变量：

| 变量 | 说明 |
|------|------|
| `WORKBENCH_URL` | 默认 `http://127.0.0.1:7520` |
| `WORKBENCH_SERVER_BIN` | server 二进制路径 |

全局快捷键：可用系统「快捷指令 / Automator / Karabiner」绑定到 `workbench-shell capture`。完整托盘 UI 可后续换 Wails，业务仍走同一 API。
