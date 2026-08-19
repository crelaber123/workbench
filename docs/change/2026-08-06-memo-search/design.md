# 备忘录搜索

## 背景

备忘列表暂无搜索入口。后端已提供 `GET /api/memos/search?q=&cursor=`（title/body `LIKE`），本需求仅补前端交互。

## 目标

- 默认不占空间：标题行仅显示放大镜按钮。
- 点击后展开关键字输入，支持防抖自动搜 + Enter 立即搜。
- ✕ / Esc 收起并清空，恢复完整列表。

## 交互

| 操作 | 行为 |
|------|------|
| 点击放大镜 | 展开输入框并聚焦 |
| 输入 | 约 300ms 防抖后搜索 |
| Enter | 取消未完成防抖，立即搜索 |
| 关键字清空 | 自动恢复 `GET /api/memos` 列表 |
| ✕ 或 Esc | 收起输入、清空关键字、恢复完整列表 |
| 无匹配 | 列表区「无匹配备忘」 |

布局：左侧 `section-head`（「备忘」旁），与「新建」同排；展开后输入框在标题行下方或同排收缩区（实现时按现有宽度择优，不挡新建）。

## 数据流与状态

| 状态 | 作用 |
|------|------|
| `searchOpen` | 是否展开搜索框 |
| `query` | 输入框文案 |
| `activeQuery` | 生效关键字（防抖/Enter 后写入） |

- `activeQuery` 空 → `listMemos`；非空 → `searchMemos(q, cursor)`。
- `refresh` / `loadMore` 均读 `activeQuery`；cursor 规则不变。
- 搜索刷新后：若当前选中仍在结果中则保留，否则取消选中。
- 新建：若正在搜索，创建成功后清空搜索并回到完整列表，再选中新项。
- 保存/删除后按当前 `activeQuery` 重新拉取。

## API（前端）

在 `web/src/api/memo.ts` 增加：

```ts
searchMemos(q: string, cursor?: number)
// → GET /api/memos/search?q=...&cursor=...
```

不改后端。

## 非目标

- FULLTEXT、标签筛选、收藏页搜索对齐（可后续）。
- 改 search SQL 或分页协议。

## 验收

1. 进入备忘页：仅见放大镜，无常驻输入框。
2. 点开输入关键字，列表按 title/body 过滤；Enter 立即生效。
3. 清空 / ✕ / Esc 后恢复全量列表且输入收起（清空时可不强制收起；✕/Esc 必须收起）。
4. 搜索态下「加载更多」正确；空结果文案正确。
5. 搜索中新建备忘可看到新项并被选中。
