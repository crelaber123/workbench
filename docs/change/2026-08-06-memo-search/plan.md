# 备忘录搜索 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 在备忘页接入已有 `/api/memos/search`，默认放大镜按钮，展开后防抖+Enter 搜索。

**Architecture:** 纯前端。`memo.ts` 增加 `searchMemos`；`Memos.tsx` 用 `searchOpen` / `query` / `activeQuery` 驱动列表；空 `activeQuery` 走 `listMemos`，非空走 search；样式复用 `.icon-btn`。不改 Go 后端。

**Tech Stack:** React + TypeScript、现有 `apiGet`、Vite 开发服。

**Spec:** `docs/change/2026-08-06-memo-search/design.md`

**Note:** 本仓前端无页面单测；各 Task 用手动验收。未经用户明确要求勿 `git commit`。

---

### Task 1: API 客户端 `searchMemos`

**Files:**
- Modify: `web/src/api/memo.ts`

**Step 1: 增加函数**

在 `listMemos` 旁增加：

```ts
export function searchMemos(q: string, cursor?: number) {
  const params = new URLSearchParams()
  params.set('q', q)
  if (cursor) params.set('cursor', String(cursor))
  return apiGet<ListResult<Memo>>(`/api/memos/search?${params.toString()}`)
}
```

**Step 2: 手测（可选）**

浏览器或 curl：`GET /api/memos/search?q=新备忘` 应返回 `{ list, hasMore }`。后端 `q` 必填，空串会 400——前端不得对空 `q` 调此接口。

**Step 3: 完成标准**

- `searchMemos` 导出；`q`/`cursor` 经 `URLSearchParams` 编码。

---

### Task 2: 列表数据层接上 `activeQuery`

**Files:**
- Modify: `web/src/pages/Memos.tsx`

**Step 1: 增加状态与拉取辅助**

```ts
const [searchOpen, setSearchOpen] = useState(false)
const [query, setQuery] = useState('')
const [activeQuery, setActiveQuery] = useState('')
const searchInputRef = useRef<HTMLInputElement>(null)
```

把 `refresh` 改为依赖 `activeQuery`：

```ts
const refresh = useCallback(async () => {
  setLoading(true)
  setError('')
  try {
    const q = activeQuery.trim()
    const data = q ? await searchMemos(q) : await listMemos()
    setList(data.list)
    setHasMore(data.hasMore)
    setSelectedId((prev) =>
      prev != null && data.list.some((m) => m.id === prev) ? prev : null,
    )
  } catch (e) {
    setError((e as Error).message || '加载失败')
  } finally {
    setLoading(false)
  }
}, [activeQuery])
```

`loadMore` 同样：有 `activeQuery` 用 `searchMemos(q, last.id)`，否则 `listMemos(last.id)`。

**Step 2: 防抖 + Enter**

```ts
useEffect(() => {
  if (!searchOpen) return
  const t = window.setTimeout(() => {
    setActiveQuery(query.trim())
  }, 300)
  return () => window.clearTimeout(t)
}, [query, searchOpen])
```

Enter：`clearTimeout` 等价于立即 `setActiveQuery(query.trim())`（可在 input `onKeyDown` 里直接 `setActiveQuery`）。

**Step 3: 关闭搜索**

```ts
function closeSearch() {
  setSearchOpen(false)
  setQuery('')
  setActiveQuery('')
}
```

Esc：在展开的 input 上 `onKeyDown` 若 `e.key === 'Escape'` 则 `closeSearch()`。

**Step 4: 新建时清搜索**

`onNew` 开头：若 `searchOpen || activeQuery`，先 `closeSearch()`（或等价清空），再 `createMemo` + `refresh` + 选中。注意 `closeSearch` 会改 `activeQuery` 触发 `refresh`——新建流程应：

1. 清空搜索状态；
2. `createMemo`；
3. 用 `listMemos()` 刷新（或等 `activeQuery` 变空后的 refresh）再 `setSelectedId`。

推荐实现：

```ts
async function onNew() {
  setSaving(true)
  setError('')
  try {
    if (searchOpen || query || activeQuery) {
      setSearchOpen(false)
      setQuery('')
      setActiveQuery('')
    }
    const m = await createMemo({ ... })
    const data = await listMemos()
    setList(data.list)
    setHasMore(data.hasMore)
    setSelectedId(m.id)
    setEditing(true)
  } catch ...
}
```

（避免与防抖 refresh 竞态时，以这次显式 `listMemos` 为准。）

**Step 5: 空结果文案**

```tsx
{!loading && list.length === 0 ? (
  <p className="muted">{activeQuery ? '无匹配备忘' : '暂无备忘'}</p>
) : null}
```

**Step 6: 完成标准**

- 改 `activeQuery` 会重新拉列表；空关键字不调 search。
- loadMore 在搜索态走 search cursor。

---

### Task 3: 放大镜 UI + 样式

**Files:**
- Modify: `web/src/pages/Memos.tsx`（`section-head` 区域）
- Modify: `web/src/App.css`（末尾或 memo 区块旁增加少量规则）

**Step 1: 标题行动作区**

结构示意：

```tsx
<div className="section-head">
  <h1>备忘</h1>
  <div className="memo-head-actions">
    {!searchOpen ? (
      <button
        type="button"
        className="icon-btn"
        title="搜索"
        aria-label="搜索"
        onClick={() => {
          setSearchOpen(true)
          // 下一帧 focus：useEffect(() => { if (searchOpen) searchInputRef.current?.focus() }, [searchOpen])
        }}
      >
        <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
          <path
            fill="currentColor"
            d="M15.5 14h-.79l-.28-.27A6.47 6.47 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
          />
        </svg>
      </button>
    ) : null}
    <button type="button" onClick={() => void onNew()} disabled={saving}>
      新建
    </button>
  </div>
</div>
{searchOpen ? (
  <div className="memo-search-bar">
    <input
      ref={searchInputRef}
      value={query}
      onChange={(e) => setQuery(e.target.value)}
      onKeyDown={(e) => {
        if (e.key === 'Enter') {
          e.preventDefault()
          setActiveQuery(query.trim())
        } else if (e.key === 'Escape') {
          e.preventDefault()
          closeSearch()
        }
      }}
      placeholder="搜索标题或正文"
      aria-label="搜索备忘"
    />
    <button
      type="button"
      className="icon-btn"
      title="关闭搜索"
      aria-label="关闭搜索"
      onClick={closeSearch}
    >
      <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
        <path
          fill="currentColor"
          d="M19 6.41 17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
        />
      </svg>
    </button>
  </div>
) : null}
```

展开后放大镜可隐藏（设计：默认仅放大镜；展开后输入 + ✕）。

**Step 2: CSS**

```css
.memo-head-actions {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.memo-search-bar {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  margin-bottom: 0.65rem;
}

.memo-search-bar input {
  flex: 1;
  min-width: 0;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  padding: 0.45rem 0.65rem;
  background: var(--panel-solid);
  outline: none;
}

.memo-search-bar input:focus {
  border-color: rgba(13, 140, 255, 0.45);
}
```

（颜色/圆角与现有 `tool-panel input` / filters 对齐即可。）

**Step 3: focus**

```ts
useEffect(() => {
  if (searchOpen) searchInputRef.current?.focus()
}, [searchOpen])
```

**Step 4: 完成标准**

- 默认无输入框；点放大镜出现输入并聚焦；✕/Esc 收起并恢复全量列表。

---

### Task 4: 手工验收

**Files:** 无代码

**Step 1: 跑通前端**

若桌面壳已在跑（`start-desktop.sh`），Vite HMR 即可；否则 `cd web && npm run dev`。

**Step 2: 对照验收清单（design.md）**

1. 进入备忘：仅放大镜，无常驻输入。
2. 输入关键字：约 300ms 后列表过滤；Enter 立即过滤。
3. 清空关键字：恢复全量（输入可仍展开）；✕/Esc：收起并恢复全量。
4. 搜索结果多页时「加载更多」仍正确；无匹配显示「无匹配备忘」。
5. 搜索中点「新建」：搜索关闭，新备忘出现并进入编辑。
6. 保存/删除后列表仍按当前搜索态刷新。

**Step 3: 完成标准**

- 上列全部通过；无控制台报错。

---

## Execution handoff

计划已保存：`docs/change/2026-08-06-memo-search/plan.md`。

请选择：

**A.** 改计划  
**B.** 按 executing-plans 在本 session 分批实现  
**C.** 不实现（任务完成）
