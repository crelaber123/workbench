# 备忘录 Mermaid 渲染

## 目标

阅读态将正文中的 ` ```mermaid ` 代码块渲染为图表；编辑态仍为源码。

## 方案

- 依赖：`mermaid`（动态 import）
- 在 `ReactMarkdown` 的 `pre`/`code` 中拦截 `language-mermaid`
- 组件：`web/src/components/MermaidBlock.tsx`
- 失败：错误提示 + `<details>` 展示源码
- 主题：`default`；不改后端

## 非目标

编辑态实时预览、暗色主题、服务端渲染。
