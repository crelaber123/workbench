# 一键部署（对齐 k-agent）

设计与计划见本目录 `design.md` / `plan.md`。

Windows 扩展见 [2026-08-07-one-click-deploy-windows](../2026-08-07-one-click-deploy-windows/)。

## 用法摘要

```bash
# 构建二进制包
./scripts/release/build-release.sh -y

# Linux
tar xzf dist/workbench-*-linux-amd64.tar.gz && cd workbench-*-linux-* && sudo ./install.sh

# macOS
tar xzf dist/workbench-*-darwin-*.tar.gz && cd workbench-*-darwin-* && ./install.sh

# Windows
./scripts/release/build-release.sh -y windows amd64
# 在 Windows 上: Expand-Archive …zip; cd …; .\install.ps1

# 源码包（Linux / macOS）
./scripts/release/build-source-release.sh
```

产物在 `dist/`。详细选项见 `scripts/release/package/README.md`。
