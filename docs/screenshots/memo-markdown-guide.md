# 个人工作台 · 备忘 Markdown 使用说明

本文档说明 Workbench「备忘与灵感」模块支持的 Markdown / GFM 语法与扩展能力，适用于工作笔记、会议纪要、技术方案与待办清单。

## 1. 文本格式

段落中可使用 **加粗**、*斜体*、***加粗斜体***、~~删除线~~，以及行内代码，例如 `workbench-server`、`/api/memos`。

外链示例：[RFC 文档查阅](https://www.rfc-editor.org/)（请按实际需要替换）。

## 2. 列表与任务

**无序列表**

- 今日总览：待办、习惯、纪念日、收藏与工具一屏收束
- 备忘与灵感：文件夹、搜索、标签、置顶与归档
- 链接收藏：多来源解析与手机框预览
- 生活模块：习惯打卡、记账流水、纪念日

**有序列表**

1. 在编辑区撰写 Markdown 正文
2. 切换至查看模式确认渲染效果
3. 需要时使用 Mermaid 绘制流程或架构图

**任务列表（GFM）**

- [x] CommonMark 基础语法
- [x] GFM：表格、删除线、任务列表
- [x] `mermaid` 代码块渲染
- [ ] 数学公式等按需扩展

## 3. 引用与分隔

> **说明**：查看模式下渲染 Markdown；编辑模式为纯文本源码。切换外观主题后，Mermaid 图会按亮色 / 暗色重新初始化。

---

## 4. 表格

| 能力 | 说明 | 状态 |
| --- | --- | --- |
| 标题 | `#` ～ `######` | 已支持 |
| 强调与链接 | 加粗 / 斜体 / 删除线 / 链接 | 已支持 |
| 列表 | 有序、无序、任务列表 | 已支持 |
| 代码 | 行内与围栏代码块 | 已支持 |
| 表格 | GFM Table | 已支持 |
| 引用 | Blockquote | 已支持 |
| Mermaid | `mermaid` 围栏代码块 | 已支持 |

## 5. 代码示例

```go
package main

import "fmt"

func Health() string {
    return `{"status":"ok"}`
}

func main() {
    fmt.Println(Health())
}
```

```json
{
  "module": "memo",
  "features": ["markdown", "gfm", "mermaid", "search", "folders", "tags"]
}
```

## 6. 流程图（Mermaid）

```mermaid
flowchart LR
  A[剪贴板 / 粘贴] --> B[收藏入库]
  B --> C{解析来源}
  C -->|抖音 / 微信 / 小红书 / 网页| D[写入收藏]
  C -->|失败| E[保留原文]
  D --> F[手机框预览]
  G[备忘 Markdown] --> H[GFM 渲染]
  H --> I[Mermaid 图]
```

## 7. 使用建议

1. 重要纪要用文件夹归档，标题保持简洁、可检索。
2. 待办类备忘勾选「待办」，便于在今日总览中集中查看。
3. 长文优先用标题层级与表格组织信息，避免大段无结构文本。

---

*Workbench · Personal OS*
