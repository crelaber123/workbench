import { useCallback, useEffect, useRef, useState } from 'react'
import {
  captureFavorite,
  createFavCategory,
  createFavTag,
  deleteFavCategory,
  deleteFavorite,
  deleteFavTag,
  listFavCategories,
  listFavorites,
  listFavTags,
  refreshFavorite,
  updateFavCategory,
  updateFavorite,
  updateFavTag,
  type FavCategory,
  type Favorite,
  type FavTag,
} from '../api/favorite'
import { readWorkbenchClipboard } from '../lib/clipboard'
import FavoriteSource from '../components/FavoriteSource'
import PhonePreview from '../components/PhonePreview'
import ThemeSelect from '../components/ThemeSelect'

const SOURCES = [
  { value: '', label: '全部来源' },
  { value: 'douyin', label: '抖音' },
  { value: 'wechat', label: '微信' },
  { value: 'xhs', label: '小红书' },
  { value: 'web', label: '网页' },
  { value: 'unknown', label: '未知' },
] as const

type PageTab = 'list' | 'categories' | 'tags'

export default function FavoritesPage() {
  const [pageTab, setPageTab] = useState<PageTab>('list')
  const [list, setList] = useState<Favorite[]>([])
  const [categories, setCategories] = useState<FavCategory[]>([])
  const [tags, setTags] = useState<FavTag[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')
  const [source, setSource] = useState('')
  const [categoryFilter, setCategoryFilter] = useState(0)
  const [tagFilter, setTagFilter] = useState(0)
  const [q, setQ] = useState('')
  const [raw, setRaw] = useState('')
  const [busy, setBusy] = useState(false)
  const rawRef = useRef<HTMLTextAreaElement | null>(null)

  const [assignOpen, setAssignOpen] = useState(false)
  const [assignFav, setAssignFav] = useState<Favorite | null>(null)
  const [assignCategoryId, setAssignCategoryId] = useState(0)
  const [assignTagIds, setAssignTagIds] = useState<number[]>([])
  const [newTagName, setNewTagName] = useState('')
  const [preview, setPreview] = useState<{ id: number; url: string; title: string } | null>(null)

  const [catName, setCatName] = useState('')
  const [catSort, setCatSort] = useState('0')
  const [editCatId, setEditCatId] = useState<number | null>(null)
  const [editCatName, setEditCatName] = useState('')
  const [editCatSort, setEditCatSort] = useState('0')

  const [tagName, setTagName] = useState('')
  const [editTagId, setEditTagId] = useState<number | null>(null)
  const [editTagName, setEditTagName] = useState('')

  const loadMeta = useCallback(async () => {
    const [cats, tgs] = await Promise.all([listFavCategories(), listFavTags()])
    setCategories(cats.list)
    setTags(tgs.list)
  }, [])

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listFavorites({
        source: source || undefined,
        categoryId: categoryFilter || undefined,
        tagId: tagFilter || undefined,
        q: q || undefined,
      })
      setList(data.list)
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [source, categoryFilter, tagFilter, q])

  useEffect(() => {
    void loadMeta().catch((e) => setError((e as Error).message || '加载分类/标签失败'))
  }, [loadMeta])

  useEffect(() => {
    if (pageTab === 'list') void refresh()
  }, [pageTab, refresh])

  function openAssign(f: Favorite) {
    setAssignFav(f)
    setAssignCategoryId(f.categoryId || 0)
    setAssignTagIds((f.tags || []).map((t) => t.id))
    setNewTagName('')
    setAssignOpen(true)
  }

  async function saveAssign() {
    if (!assignFav) return
    setBusy(true)
    setError('')
    try {
      await updateFavorite(assignFav.id, {
        categoryId: assignCategoryId,
        tagIds: assignTagIds,
        setTags: true,
      })
      setAssignOpen(false)
      setAssignFav(null)
      await refresh()
      await loadMeta()
    } catch (e) {
      setError((e as Error).message || '保存分类/标签失败')
    } finally {
      setBusy(false)
    }
  }

  async function onPasteClipboard() {
    setError('')
    try {
      const text = await readWorkbenchClipboard()
      if (!text.trim()) {
        setError('剪贴板为空')
        return
      }
      setRaw((prev) => (prev ? `${prev}\n${text}` : text))
      rawRef.current?.focus()
    } catch (e) {
      setError((e as Error).message || '读取剪贴板失败')
    }
  }

  async function afterCapture(fav: Favorite) {
    setRaw('')
    await refresh()
    await loadMeta()
    openAssign(fav)
  }

  async function onCapture() {
    if (!raw.trim()) return
    setBusy(true)
    setError('')
    try {
      const fav = await captureFavorite(raw)
      await afterCapture(fav)
    } catch (e) {
      setError((e as Error).message || '入库失败')
    } finally {
      setBusy(false)
    }
  }

  async function onPasteAndCapture() {
    setBusy(true)
    setError('')
    try {
      const text = (await readWorkbenchClipboard()).trim()
      if (!text) {
        setError('剪贴板为空')
        return
      }
      setRaw(text)
      const fav = await captureFavorite(text)
      await afterCapture(fav)
    } catch (e) {
      setError((e as Error).message || '入库失败')
    } finally {
      setBusy(false)
    }
  }

  async function loadMore() {
    if (!hasMore || loadingMore || !list.length) return
    setLoadingMore(true)
    try {
      const data = await listFavorites({
        cursor: list[list.length - 1].id,
        source: source || undefined,
        categoryId: categoryFilter || undefined,
        tagId: tagFilter || undefined,
        q: q || undefined,
      })
      setList((prev) => prev.concat(data.list))
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载更多失败')
    } finally {
      setLoadingMore(false)
    }
  }

  async function onRefreshRow(id: number) {
    setBusy(true)
    setError('')
    try {
      await refreshFavorite(id)
      await refresh()
    } catch (e) {
      setError((e as Error).message || '重新解析失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(id: number) {
    setBusy(true)
    try {
      await deleteFavorite(id)
      await refresh()
    } catch (e) {
      setError((e as Error).message || '删除失败')
    } finally {
      setBusy(false)
    }
  }

  function toggleAssignTag(id: number) {
    setAssignTagIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  async function onCreateTagInAssign() {
    const name = newTagName.trim()
    if (!name) return
    setBusy(true)
    try {
      const t = await createFavTag(name)
      await loadMeta()
      setAssignTagIds((prev) => (prev.includes(t.id) ? prev : [...prev, t.id]))
      setNewTagName('')
    } catch (e) {
      setError((e as Error).message || '创建标签失败')
    } finally {
      setBusy(false)
    }
  }

  async function onCreateCategory() {
    const name = catName.trim()
    if (!name) return
    setBusy(true)
    setError('')
    try {
      await createFavCategory(name, Number(catSort) || 0)
      setCatName('')
      setCatSort('0')
      await loadMeta()
    } catch (e) {
      setError((e as Error).message || '创建分类失败')
    } finally {
      setBusy(false)
    }
  }

  async function onSaveCategory() {
    if (editCatId == null) return
    setBusy(true)
    try {
      await updateFavCategory(editCatId, {
        name: editCatName.trim(),
        sort: Number(editCatSort) || 0,
      })
      setEditCatId(null)
      await loadMeta()
    } catch (e) {
      setError((e as Error).message || '更新分类失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDeleteCategory(id: number) {
    setBusy(true)
    try {
      await deleteFavCategory(id)
      if (categoryFilter === id) setCategoryFilter(0)
      await loadMeta()
      await refresh()
    } catch (e) {
      setError((e as Error).message || '删除分类失败')
    } finally {
      setBusy(false)
    }
  }

  async function onCreateTag() {
    const name = tagName.trim()
    if (!name) return
    setBusy(true)
    try {
      await createFavTag(name)
      setTagName('')
      await loadMeta()
    } catch (e) {
      setError((e as Error).message || '创建标签失败')
    } finally {
      setBusy(false)
    }
  }

  async function onSaveTag() {
    if (editTagId == null) return
    setBusy(true)
    try {
      await updateFavTag(editTagId, editTagName.trim())
      setEditTagId(null)
      await loadMeta()
      await refresh()
    } catch (e) {
      setError((e as Error).message || '更新标签失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDeleteTag(id: number) {
    setBusy(true)
    try {
      await deleteFavTag(id)
      if (tagFilter === id) setTagFilter(0)
      await loadMeta()
      await refresh()
    } catch (e) {
      setError((e as Error).message || '删除标签失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="stack">
      <header className="page-head">
        <h1>抖音微信收藏</h1>
        <p className="muted">解析入库后选择分类与标签 · 点击标题手机预览</p>
      </header>

      <div className="tabs" role="tablist">
        {(
          [
            { key: 'list', label: '收藏列表' },
            { key: 'categories', label: '分类管理' },
            { key: 'tags', label: '标签管理' },
          ] as const
        ).map((t) => (
          <button
            key={t.key}
            type="button"
            role="tab"
            aria-selected={pageTab === t.key}
            className={pageTab === t.key ? 'tab active' : 'tab'}
            onClick={() => setPageTab(t.key)}
          >
            {t.label}
          </button>
        ))}
      </div>

      {error ? <p className="error">{error}</p> : null}

      {pageTab === 'list' ? (
        <>
          <div className="tool-panel">
            <h2>快速入库</h2>
            <textarea
              ref={rawRef}
              rows={3}
              value={raw}
              onChange={(e) => setRaw(e.target.value)}
              placeholder="粘贴抖音 / 微信 / 小红书 / 网页分享文案或链接"
            />
            <div className="actions">
              <button type="button" className="ghost" onClick={() => void onPasteClipboard()} disabled={busy}>
                粘贴剪贴板
              </button>
              <button type="button" onClick={() => void onPasteAndCapture()} disabled={busy}>
                粘贴并保存
              </button>
              <button type="button" onClick={() => void onCapture()} disabled={busy || !raw.trim()}>
                保存
              </button>
            </div>
          </div>

          <div className="filters">
            <ThemeSelect
              value={source}
              options={SOURCES.map((s) => ({
                value: s.value,
                label: s.value ? (
                  <>
                    <FavoriteSource source={s.value} />
                    <span>{s.label}</span>
                  </>
                ) : (
                  s.label
                ),
              }))}
              onChange={setSource}
              placeholder="来源"
            />
            <ThemeSelect
              value={categoryFilter}
              options={[
                { value: 0, label: '全部分类' },
                ...categories.map((c) => ({ value: c.id, label: c.name })),
              ]}
              onChange={setCategoryFilter}
              placeholder="分类"
            />
            <ThemeSelect
              value={tagFilter}
              options={[
                { value: 0, label: '全部标签' },
                ...tags.map((t) => ({ value: t.id, label: t.name })),
              ]}
              onChange={setTagFilter}
              placeholder="标签"
            />
            <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="搜索标题 / 描述" />
            <button type="button" onClick={() => void refresh()}>
              筛选
            </button>
          </div>

          {loading ? <p className="muted">加载中…</p> : null}
          {!loading && list.length === 0 ? <p className="muted">暂无条目</p> : null}

          {list.length > 0 ? (
            <div className="table-wrap panel">
              <table className="data-table fav-table">
                <thead>
                  <tr>
                    <th className="col-id">ID</th>
                    <th className="col-source">来源</th>
                    <th className="col-cat">分类</th>
                    <th className="col-title">标题</th>
                    <th className="col-desc">描述</th>
                    <th className="col-tags">标签</th>
                    <th className="col-actions">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((f) => (
                    <tr key={f.id}>
                      <td className="mono">{f.id}</td>
                      <td>
                        <FavoriteSource source={f.source} />
                      </td>
                      <td>{f.category?.name || (f.categoryId ? `#${f.categoryId}` : '—')}</td>
                      <td className="cell-title">
                        {f.url ? (
                          <button
                            type="button"
                            className="title-link"
                            title={f.url}
                            onClick={() => setPreview({ id: f.id, url: f.url, title: f.title || '' })}
                          >
                            {f.title || '预览链接'}
                          </button>
                        ) : (
                          f.title || '—'
                        )}
                      </td>
                      <td className="cell-desc">
                        <div className="cell-desc-inner" title={f.summary || undefined}>
                          {f.summary || '—'}
                        </div>
                      </td>
                      <td>
                        <div className="tag-chips">
                          {(f.tags || []).length === 0
                            ? '—'
                            : (f.tags || []).map((t) => (
                                <span key={t.id} className="chip">
                                  {t.name}
                                </span>
                              ))}
                        </div>
                      </td>
                      <td>
                        <div className="row-actions row-actions-inline">
                          <button
                            type="button"
                            className="icon-btn"
                            title="分类标签"
                            aria-label="分类标签"
                            disabled={busy}
                            onClick={() => openAssign(f)}
                          >
                            <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                              <path
                                fill="currentColor"
                                d="M21.4 11.6 12.4 2.6c-.4-.4-.9-.6-1.4-.6H4c-1.1 0-2 .9-2 2v7c0 .5.2 1 .6 1.4l9 9c.8.8 2 .8 2.8 0l7-7c.8-.8.8-2 0-2.8zM6.5 8C5.7 8 5 7.3 5 6.5S5.7 5 6.5 5 8 5.7 8 6.5 7.3 8 6.5 8z"
                              />
                            </svg>
                          </button>
                          <button
                            type="button"
                            className="icon-btn"
                            title="重解析"
                            aria-label="重解析"
                            disabled={busy}
                            onClick={() => void onRefreshRow(f.id)}
                          >
                            <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                              <path
                                fill="currentColor"
                                d="M17.65 6.35A7.95 7.95 0 0 0 12 4V1L7 6l5 5V7c2.76 0 5 2.24 5 5a5 5 0 0 1-8.17 3.83l-1.42 1.42A6.98 6.98 0 0 0 19 12c0-1.94-.78-3.7-2.05-4.97zM6 12c0-1.48.52-2.84 1.36-3.91l1.42 1.42A4.96 4.96 0 0 0 7 12c0 2.76 2.24 5 5 5v-4l5 5-5 5v-3a7 7 0 0 1-7-7z"
                              />
                            </svg>
                          </button>
                          <button
                            type="button"
                            className="icon-btn icon-btn-danger"
                            title="删除"
                            aria-label="删除"
                            disabled={busy}
                            onClick={() => void onDelete(f.id)}
                          >
                            <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
                              <path
                                fill="currentColor"
                                d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"
                              />
                            </svg>
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}

          {hasMore ? (
            <button type="button" onClick={() => void loadMore()} disabled={loadingMore}>
              {loadingMore ? '加载中…' : '加载更多'}
            </button>
          ) : null}
        </>
      ) : null}

      {pageTab === 'categories' ? (
        <section className="tool-panel stack">
          <h2>分类管理</h2>
          <div className="filters">
            <input value={catName} onChange={(e) => setCatName(e.target.value)} placeholder="新分类名称" />
            <input
              value={catSort}
              onChange={(e) => setCatSort(e.target.value)}
              placeholder="排序"
              style={{ maxWidth: 100 }}
            />
            <button type="button" disabled={busy || !catName.trim()} onClick={() => void onCreateCategory()}>
              新增分类
            </button>
          </div>
          <div className="table-wrap panel">
            <table className="data-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>名称</th>
                  <th>排序</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {categories.map((c) => (
                  <tr key={c.id}>
                    <td className="mono">{c.id}</td>
                    <td>
                      {editCatId === c.id ? (
                        <input value={editCatName} onChange={(e) => setEditCatName(e.target.value)} />
                      ) : (
                        c.name
                      )}
                    </td>
                    <td>
                      {editCatId === c.id ? (
                        <input value={editCatSort} onChange={(e) => setEditCatSort(e.target.value)} />
                      ) : (
                        c.sort
                      )}
                    </td>
                    <td>
                      <div className="row-actions row-actions-inline">
                        {editCatId === c.id ? (
                          <>
                            <button type="button" disabled={busy} onClick={() => void onSaveCategory()}>
                              保存
                            </button>
                            <button type="button" className="ghost" onClick={() => setEditCatId(null)}>
                              取消
                            </button>
                          </>
                        ) : (
                          <>
                            <button
                              type="button"
                              className="ghost"
                              onClick={() => {
                                setEditCatId(c.id)
                                setEditCatName(c.name)
                                setEditCatSort(String(c.sort))
                              }}
                            >
                              编辑
                            </button>
                            <button
                              type="button"
                              className="danger"
                              disabled={busy}
                              onClick={() => void onDeleteCategory(c.id)}
                            >
                              删除
                            </button>
                          </>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      {pageTab === 'tags' ? (
        <section className="tool-panel stack">
          <h2>标签管理</h2>
          <div className="filters">
            <input value={tagName} onChange={(e) => setTagName(e.target.value)} placeholder="新标签名称" />
            <button type="button" disabled={busy || !tagName.trim()} onClick={() => void onCreateTag()}>
              新增标签
            </button>
          </div>
          <div className="table-wrap panel">
            <table className="data-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>名称</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {tags.map((t) => (
                  <tr key={t.id}>
                    <td className="mono">{t.id}</td>
                    <td>
                      {editTagId === t.id ? (
                        <input value={editTagName} onChange={(e) => setEditTagName(e.target.value)} />
                      ) : (
                        t.name
                      )}
                    </td>
                    <td>
                      <div className="row-actions row-actions-inline">
                        {editTagId === t.id ? (
                          <>
                            <button type="button" disabled={busy} onClick={() => void onSaveTag()}>
                              保存
                            </button>
                            <button type="button" className="ghost" onClick={() => setEditTagId(null)}>
                              取消
                            </button>
                          </>
                        ) : (
                          <>
                            <button
                              type="button"
                              className="ghost"
                              onClick={() => {
                                setEditTagId(t.id)
                                setEditTagName(t.name)
                              }}
                            >
                              编辑
                            </button>
                            <button
                              type="button"
                              className="danger"
                              disabled={busy}
                              onClick={() => void onDeleteTag(t.id)}
                            >
                              删除
                            </button>
                          </>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      {assignOpen && assignFav ? (
        <div className="modal-backdrop" role="presentation" onClick={() => setAssignOpen(false)}>
          <div
            className="modal panel"
            role="dialog"
            aria-modal="true"
            aria-labelledby="assign-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="assign-title">选择分类与标签</h2>
            <p className="muted assign-title-line">{assignFav.title || '未命名'}</p>

            <label className="field">
              分类
              <ThemeSelect
                value={assignCategoryId}
                options={[
                  { value: 0, label: '未分类' },
                  ...categories.map((c) => ({ value: c.id, label: c.name })),
                ]}
                onChange={setAssignCategoryId}
                placeholder="选择分类"
              />
            </label>

            <div className="field">
              <span>标签</span>
              <div className="tag-pick">
                {tags.length === 0 ? <span className="muted">暂无标签，可在下方新建</span> : null}
                {tags.map((t) => {
                  const on = assignTagIds.includes(t.id)
                  return (
                    <button
                      key={t.id}
                      type="button"
                      className={on ? 'chip chip-on' : 'chip chip-btn'}
                      onClick={() => toggleAssignTag(t.id)}
                    >
                      {t.name}
                    </button>
                  )
                })}
              </div>
              <div className="filters" style={{ marginTop: '0.5rem' }}>
                <input
                  value={newTagName}
                  onChange={(e) => setNewTagName(e.target.value)}
                  placeholder="新建标签并选中"
                />
                <button type="button" className="ghost" disabled={busy || !newTagName.trim()} onClick={() => void onCreateTagInAssign()}>
                  新建
                </button>
              </div>
            </div>

            <div className="actions">
              <button type="button" className="ghost" onClick={() => setAssignOpen(false)}>
                稍后
              </button>
              <button type="button" disabled={busy} onClick={() => void saveAssign()}>
                保存
              </button>
            </div>
          </div>
        </div>
      ) : null}

      {preview ? (
        <PhonePreview
          favoriteId={preview.id}
          url={preview.url}
          title={preview.title}
          onClose={() => setPreview(null)}
        />
      ) : null}
    </div>
  )
}
