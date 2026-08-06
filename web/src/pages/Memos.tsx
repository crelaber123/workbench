import { useCallback, useEffect, useState } from 'react'
import {
  createMemo,
  deleteMemo,
  listMemos,
  updateMemo,
  type Memo,
} from '../api/memo'

export default function MemosPage() {
  const [list, setList] = useState<Memo[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [isTodo, setIsTodo] = useState(false)
  const [isDone, setIsDone] = useState(false)
  const [tagText, setTagText] = useState('')
  const [saving, setSaving] = useState(false)

  const selected = list.find((m) => m.id === selectedId) || null

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listMemos()
      setList(data.list)
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  useEffect(() => {
    if (!selected) {
      setTitle('')
      setBody('')
      setIsTodo(false)
      setIsDone(false)
      setTagText('')
      return
    }
    setTitle(selected.title)
    setBody(selected.body)
    setIsTodo(selected.isTodo === 1)
    setIsDone(selected.isDone === 1)
    setTagText((selected.tags || []).map((t) => t.name).join(', '))
  }, [selected])

  async function loadMore() {
    if (!hasMore || loadingMore || list.length === 0) return
    setLoadingMore(true)
    try {
      const last = list[list.length - 1]
      const data = await listMemos(last.id)
      setList((prev) => prev.concat(data.list))
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载更多失败')
    } finally {
      setLoadingMore(false)
    }
  }

  async function onNew() {
    setSaving(true)
    setError('')
    try {
      const m = await createMemo({ title: '新备忘', body: '', isTodo: 0 })
      await refresh()
      setSelectedId(m.id)
    } catch (e) {
      setError((e as Error).message || '创建失败')
    } finally {
      setSaving(false)
    }
  }

  async function onSave() {
    if (!selectedId) return
    setSaving(true)
    setError('')
    try {
      const tagNames = tagText
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
      await updateMemo(selectedId, {
        title,
        body,
        isTodo: isTodo ? 1 : 0,
        isDone: isDone ? 1 : 0,
        tagNames,
      })
      await refresh()
    } catch (e) {
      setError((e as Error).message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  async function onDelete() {
    if (!selectedId) return
    setSaving(true)
    try {
      await deleteMemo(selectedId)
      setSelectedId(null)
      await refresh()
    } catch (e) {
      setError((e as Error).message || '删除失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="memos-layout">
      <aside className="memo-list">
        <div className="section-head">
          <h1>备忘</h1>
          <button type="button" onClick={() => void onNew()} disabled={saving}>
            新建
          </button>
        </div>
        {loading ? <p className="muted">加载中…</p> : null}
        {error ? <p className="error">{error}</p> : null}
        {!loading && list.length === 0 ? <p className="muted">暂无备忘</p> : null}
        <ul className="plain-list">
          {list.map((m) => (
            <li key={m.id}>
              <button
                type="button"
                className={m.id === selectedId ? 'list-item active' : 'list-item'}
                onClick={() => setSelectedId(m.id)}
              >
                {m.title || '无标题'}
                {m.isTodo === 1 ? (m.isDone === 1 ? ' ✓' : ' ○') : ''}
              </button>
            </li>
          ))}
        </ul>
        {hasMore ? (
          <button type="button" onClick={() => void loadMore()} disabled={loadingMore}>
            {loadingMore ? '加载中…' : '加载更多'}
          </button>
        ) : null}
      </aside>

      <section className="memo-editor">
        {!selectedId ? (
          <p className="muted">选择或新建一条备忘</p>
        ) : (
          <>
            <input
              className="title-input"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="标题"
            />
            <label className="check">
              <input
                type="checkbox"
                checked={isTodo}
                onChange={(e) => setIsTodo(e.target.checked)}
              />
              待办
            </label>
            <label className="check">
              <input
                type="checkbox"
                checked={isDone}
                onChange={(e) => setIsDone(e.target.checked)}
                disabled={!isTodo}
              />
              完成
            </label>
            <input
              value={tagText}
              onChange={(e) => setTagText(e.target.value)}
              placeholder="标签，逗号分隔"
            />
            <textarea
              value={body}
              onChange={(e) => setBody(e.target.value)}
              placeholder="正文 Markdown"
              rows={16}
            />
            <div className="actions">
              <button type="button" onClick={() => void onSave()} disabled={saving}>
                保存
              </button>
              <button type="button" className="danger" onClick={() => void onDelete()} disabled={saving}>
                删除
              </button>
            </div>
          </>
        )}
      </section>
    </div>
  )
}
