# 一键部署 — Windows 扩展

在 [2026-08-06-one-click-deploy](../2026-08-06-one-click-deploy/) 基础上增加 Windows amd64 用户态安装（含桌面壳）。

设计 / 计划：`design.md`、`plan.md`。

## 用法摘要

```bash
# 构建 Windows 包（非 Windows 宿主可交叉编 server，shell 会跳过）
./scripts/release/build-release.sh -y 1.0.0 windows amd64
```

```powershell
# Windows：解压后
Expand-Archive workbench-1.0.0-windows-amd64.zip
cd workbench-1.0.0-windows-amd64
.\install.ps1
```

产物：`dist/workbench-*-windows-amd64.zip`。详见 `scripts/release/package/README.md`。
