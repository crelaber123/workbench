# 备忘录 Mermaid Implementation Plan

> 已按用户要求直接实现，无需分批确认。

**Goal:** 阅读态渲染 ` ```mermaid ` 代码块。

**Done:**
1. `npm install mermaid`
2. `MermaidBlock.tsx` + `MemoMarkdown.tsx`
3. `Memos.tsx` 阅读态改用 `MemoMarkdown`
4. `App.css` 图表/错误样式
5. `tsc --noEmit` 通过
