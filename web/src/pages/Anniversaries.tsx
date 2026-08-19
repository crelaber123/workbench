import { useCallback, useEffect, useState } from 'react'
import {
  createAnniversary,
  deleteAnniversary,
  listAnniversaries,
  updateAnniversary,
  type Anniversary,
} from '../api/anniversary'
import Calendar from '../components/Calendar'

function dateOnly(s: string) {
  return (s || '').slice(0, 10)
}

export default function AnniversariesPage() {
  const [list, setList] = useState<Anniversary[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [title, setTitle] = useState('')
  const [eventOn, setEventOn] = useState('')
  const [cycle, setCycle] = useState('yearly')
  const [remindDays, setRemindDays] = useState('7')
  const [note, setNote] = useState('')
  const [editId, setEditId] = useState<number | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await listAnniversaries()
      setList(data.list)
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  function resetForm() {
    setEditId(null)
    setTitle('')
    setEventOn('')
    setCycle('yearly')
    setRemindDays('7')
    setNote('')
  }

  function startEdit(a: Anniversary) {
    setEditId(a.id)
    setTitle(a.title)
    setEventOn(dateOnly(a.eventOn))
    setCycle(a.cycle || 'once')
    setRemindDays(String(a.remindDays ?? 7))
    setNote(a.note || '')
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!title.trim() || !eventOn) return
    setBusy(true)
    try {
      const payload = {
        title: title.trim(),
        eventOn,
        cycle,
        remindDays: Number(remindDays) || 0,
        note,
      }
      if (editId != null) {
        await updateAnniversary(editId, payload)
      } else {
        await createAnniversary(payload)
      }
      resetForm()
      await refresh()
    } catch (err) {
      setError((err as Error).message || '保存失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(id: number) {
    if (!confirm('确定删除该纪念日？')) return
    setBusy(true)
    try {
      await deleteAnniversary(id)
      if (editId === id) resetForm()
      await refresh()
    } catch (err) {
      setError((err as Error).message || '删除失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="stack life-page anniv-page">
      <header className="page-head">
        <h1>纪念日</h1>
        <p className="muted">一次性或每年重复提醒</p>
      </header>

      {error ? <p className="error">错误：{error}</p> : null}

      <section className="panel life-compose anniv-compose">
        <h2>{editId != null ? '编辑纪念日' : '新建纪念日'}</h2>
        <form className="anniv-compose-grid" onSubmit={onSubmit}>
          <div className="life-form anniv-fields">
            <div className="life-form-grid anniv-fields-grid">
              <label className="field-inline life-grow">
                <span>标题</span>
                <input
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder="标题"
                  disabled={busy}
                />
              </label>
              <div className="field-inline">
                <span>周期</span>
                <div className="seg-control" role="group" aria-label="周期">
                  <button
                    type="button"
                    className={cycle === 'yearly' ? 'seg active' : 'seg'}
                    disabled={busy}
                    onClick={() => setCycle('yearly')}
                  >
                    每年
                  </button>
                  <button
                    type="button"
                    className={cycle === 'once' ? 'seg active' : 'seg'}
                    disabled={busy}
                    onClick={() => setCycle('once')}
                  >
                    一次
                  </button>
                </div>
              </div>
              <label className="field-inline">
                <span>提前提醒（天）</span>
                <input
                  value={remindDays}
                  onChange={(e) => setRemindDays(e.target.value)}
                  placeholder="天数"
                  inputMode="numeric"
                  disabled={busy}
                />
              </label>
              <label className="field-inline life-grow anniv-note">
                <span>备注</span>
                <input
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  placeholder="可选"
                  disabled={busy}
                />
              </label>
            </div>
            <div className="actions">
              <button type="submit" disabled={busy || !title.trim() || !eventOn}>
                {editId != null ? '保存' : '添加'}
              </button>
              {editId != null ? (
                <button type="button" className="ghost" disabled={busy} onClick={resetForm}>
                  取消编辑
                </button>
              ) : null}
            </div>
          </div>
          <div className="anniv-picker-wrap">
            <span className="anniv-picker-label">日期</span>
            <Calendar mode="day" value={eventOn} onChange={setEventOn} disabled={busy} />
          </div>
        </form>
      </section>

      <section className="panel life-list-panel">
        <h2>全部纪念日</h2>
        {loading ? (
          <p className="muted">加载中…</p>
        ) : list.length === 0 ? (
          <p className="muted">暂无纪念日</p>
        ) : (
          <ul className="life-card-list">
            {list.map((a) => (
              <li key={a.id} className={editId === a.id ? 'life-card selected' : 'life-card'}>
                <div className="life-card-main static">
                  <span className={`life-card-icon ${a.cycle === 'yearly' ? 'accent' : 'ok'}`}>
                    {a.cycle === 'yearly' ? '年' : '次'}
                  </span>
                  <span className="life-card-body">
                    <strong>
                      {a.title}{' '}
                      <span className="life-pill">{a.cycle === 'yearly' ? '每年' : '一次'}</span>
                    </strong>
                    <span className="muted">
                      {dateOnly(a.eventOn)} · 提前 {a.remindDays} 天
                      {a.note ? ` · ${a.note}` : ''}
                    </span>
                  </span>
                </div>
                <div className="life-card-actions">
                  <button type="button" className="ghost" disabled={busy} onClick={() => startEdit(a)}>
                    编辑
                  </button>
                  <button
                    type="button"
                    className="ghost danger-text"
                    disabled={busy}
                    onClick={() => void onDelete(a.id)}
                  >
                    删除
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
