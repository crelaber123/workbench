import { useCallback, useEffect, useState } from 'react'
import {
  captureFavorite,
  deleteFavorite,
  listFavorites,
  updateFavorite,
  type Favorite,
} from '../api/favorite'

const SOURCES = [
  { value: '', label: '全部' },
  { value: 'douyin', label: '抖音' },
  { value: 'wechat', label: '微信' },
  { value: 'web', label: '网页' },
  { value: 'unknown', label: '未知' },
]

export default function FavoritesPage() {
  const [list, setList] = useState<Favorite[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')
  const [source, setSource] = useState('')
  const [q, setQ] = useState('')
  const [raw, setRaw] = useState('')
  const [busy, setBusy] = useState(false)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listFavorites({ source: source || undefined, q: q || undefined })
      setList(data.list)
      setHasMore(data.hasMore)
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [source, q])

  useEffect(() => {
    void refresh()
  }, [refresh])

  async function onCapture() {
    if (!raw.trim()) return
    setBusy(true)
    setError('')
    try {
      await captureFavorite(raw)
      setRaw('')
      await refresh()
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

  async function onSaveNote(f: Favorite, note: string, title: string) {
    setBusy(true)
    try {
      await updateFavorite(f.id, { note, title })
      await refresh()
    } catch (e) {
      setError((e as Error).message || '更新失败')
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

  return (
    <div className="stack">
      <header className="page-head">
        <h1>收藏</h1>
        <p className="muted">粘贴分享文案或链接一键入库</p>
      </header>

      <div className="tool-panel">
        <textarea
          rows={3}
          value={raw}
          onChange={(e) => setRaw(e.target.value)}
          placeholder="粘贴抖音/微信/网页链接或分享文案"
        />
        <button type="button" onClick={() => void onCapture()} disabled={busy}>
          保存到收藏
        </button>
      </div>

      <div className="filters">
        <select value={source} onChange={(e) => setSource(e.target.value)}>
          {SOURCES.map((s) => (
            <option key={s.value || 'all'} value={s.value}>
              {s.label}
            </option>
          ))}
        </select>
        <input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="搜索标题/链接/备注"
        />
        <button type="button" onClick={() => void refresh()}>
          筛选
        </button>
      </div>

      {loading ? <p className="muted">加载中…</p> : null}
      {error ? <p className="error">{error}</p> : null}
      {!loading && list.length === 0 ? <p className="muted">暂无收藏</p> : null}

      <ul className="fav-list">
        {list.map((f) => (
          <FavoriteRow
            key={f.id}
            item={f}
            busy={busy}
            onSave={(note, title) => void onSaveNote(f, note, title)}
            onDelete={() => void onDelete(f.id)}
          />
        ))}
      </ul>
      {hasMore ? (
        <button type="button" onClick={() => void loadMore()} disabled={loadingMore}>
          {loadingMore ? '加载中…' : '加载更多'}
        </button>
      ) : null}
    </div>
  )
}

function FavoriteRow({
  item,
  busy,
  onSave,
  onDelete,
}: {
  item: Favorite
  busy: boolean
  onSave: (note: string, title: string) => void
  onDelete: () => void
}) {
  const [title, setTitle] = useState(item.title)
  const [note, setNote] = useState(item.note)
  useEffect(() => {
    setTitle(item.title)
    setNote(item.note)
  }, [item.id, item.title, item.note])

  return (
    <li className="fav-item">
      <div className="fav-meta">
        <span className="tag">{item.source}</span>
        {item.url ? (
          <a href={item.url} target="_blank" rel="noreferrer">
            打开原链
          </a>
        ) : null}
      </div>
      <input value={title} onChange={(e) => setTitle(e.target.value)} />
      <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="备注" />
      <div className="actions">
        <button type="button" disabled={busy} onClick={() => onSave(note, title)}>
          保存
        </button>
        <button type="button" className="danger" disabled={busy} onClick={onDelete}>
          删除
        </button>
      </div>
    </li>
  )
}
