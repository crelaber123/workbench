import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { fetchDashboard, type Dashboard } from '../api/memo'
import { checkHabit } from '../api/habit'
import { formatYuan } from '../api/ledger'
import { TOOL_LABEL } from '../api/tool'
import DashClockCalendar from '../components/DashClockCalendar'
import FavoriteSource from '../components/FavoriteSource'
import PhonePreview from '../components/PhonePreview'

function todayStr() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export default function DashboardPage() {
  const [data, setData] = useState<Dashboard | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busyId, setBusyId] = useState<number | null>(null)
  const [preview, setPreview] = useState<{ id: number; url: string; title: string } | null>(null)

  const load = useCallback(() => {
    setLoading(true)
    return fetchDashboard()
      .then((d) => {
        setData(d)
        setError('')
      })
      .catch((e: Error) => {
        setError(e.message || '加载失败')
      })
      .finally(() => {
        setLoading(false)
      })
  }, [])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    fetchDashboard()
      .then((d) => {
        if (!cancelled) {
          setData(d)
          setError('')
        }
      })
      .catch((e: Error) => {
        if (!cancelled) setError(e.message || '加载失败')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  async function onCheckHabit(id: number) {
    setBusyId(id)
    try {
      await checkHabit(id, { day: todayStr() })
      await load()
    } catch (e) {
      setError((e as Error).message || '打卡失败')
    } finally {
      setBusyId(null)
    }
  }

  if (loading && !data) return <p className="muted">加载中…</p>
  if (error && !data) return <p className="error">错误：{error}</p>
  if (!data) return <p className="muted">暂无数据</p>

  const habits = data.habitsToday || []
  const anniversaries = data.anniversariesSoon || []
  const brief = data.ledgerMonthBrief

  return (
    <div className="stack">
      <header className="page-head">
        <h1>今日总览</h1>
        <p className="muted">待办、备忘、习惯、纪念日、收藏与工具，一屏收束</p>
      </header>

      {error ? <p className="error">错误：{error}</p> : null}

      <div className="dash-top">
        <DashClockCalendar />

        <section className="panel dash-fav">
          <div className="section-head">
            <h2>最近备忘</h2>
            <Link to="/memos">全部</Link>
          </div>
          {(data.recentMemos || []).length === 0 ? (
            <p className="muted">
              暂无备忘 · <Link to="/memos">去添加</Link>
            </p>
          ) : (
            <ul className="plain-list">
              {(data.recentMemos || []).map((m) => (
                <li key={m.id}>
                  <Link to={`/memos?id=${m.id}`}>{m.title || '无标题'}</Link>
                  {m.isTodo === 1 ? (
                    <span className="muted"> {m.isDone === 1 ? '✓' : '○'}</span>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <div className="dash-grid">
        <section className="panel">
          <div className="section-head">
            <h2>今日习惯</h2>
            <Link to="/habits">全部</Link>
          </div>
          <p className="muted habit-tip">勾选即完成今日打卡，提交后不可撤销。</p>
          {habits.length === 0 ? (
            <p className="muted">
              今日无应打卡习惯 · <Link to="/habits">去添加</Link>
            </p>
          ) : (
            <ul className="plain-list">
              {habits.map((h) => (
                <li key={h.habit.id} className="life-row">
                  <label className={h.done ? 'habit-check done' : 'habit-check'}>
                    <input
                      type="checkbox"
                      checked={h.done}
                      disabled={h.done || busyId === h.habit.id}
                      title={h.done ? '今日已打卡' : '打卡完成今日目标'}
                      onChange={() => {
                        if (!h.done) void onCheckHabit(h.habit.id)
                      }}
                    />
                    <span>
                      {h.habit.name}
                      {h.done ? <span className="muted"> · 已打卡</span> : null}
                      {!h.done && h.habit.target > 1 ? (
                        <span className="muted">
                          {' '}
                          {h.count}/{h.habit.target}
                        </span>
                      ) : null}
                    </span>
                  </label>
                  {h.streak > 0 ? <span className="muted">连续 {h.streak} 天</span> : null}
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="panel">
          <div className="section-head">
            <h2>临近纪念日</h2>
            <Link to="/anniversaries">全部</Link>
          </div>
          {anniversaries.length === 0 ? (
            <p className="muted">
              暂无临近项 · <Link to="/anniversaries">去添加</Link>
            </p>
          ) : (
            <ul className="plain-list">
              {anniversaries.map((a) => (
                <li key={a.anniversary.id}>
                  <Link to="/anniversaries">{a.anniversary.title}</Link>{' '}
                  <span className="tag">{a.anniversary.cycle === 'yearly' ? '每年' : '一次'}</span>
                  <span className="muted">
                    {' '}
                    {a.daysLeft === 0 ? '今天' : `${a.daysLeft} 天后`} · {a.nextOn}
                  </span>
                </li>
              ))}
            </ul>
          )}
          {brief ? (
            <p className="muted" style={{ marginTop: '0.75rem' }}>
              本月记账 收 ¥{formatYuan(brief.income)} / 支 ¥{formatYuan(brief.expense)} ·{' '}
              <Link to="/ledger">记账</Link>
            </p>
          ) : null}
        </section>

        <section className="panel">
          <div className="section-head">
            <h2>最近抖音微信收藏</h2>
            <Link to="/favorites">全部</Link>
          </div>
          {data.recentFavorites.length === 0 ? (
            <p className="muted">暂无条目</p>
          ) : (
            <ul className="plain-list titles-one-line">
              {data.recentFavorites.map((f) => (
                <li key={f.id}>
                  <FavoriteSource source={f.source} />
                  {f.url ? (
                    <button
                      type="button"
                      className="title-link"
                      title={f.title || f.url}
                      onClick={() => setPreview({ id: f.id, url: f.url, title: f.title || '' })}
                    >
                      {f.title || '预览链接'}
                    </button>
                  ) : (
                    <span className="title-text" title={f.title || undefined}>
                      {f.title || '无标题'}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="panel">
          <div className="section-head">
            <h2>待办</h2>
            <Link to="/memos">全部</Link>
          </div>
          {data.todos.length === 0 ? (
            <p className="muted">暂无未完成待办</p>
          ) : (
            <ul className="plain-list">
              {data.todos.map((t) => (
                <li key={t.id}>
                  <Link to={`/memos?id=${t.id}`}>{t.title || '无标题'}</Link>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="panel">
          <div className="section-head">
            <h2>常用工具</h2>
            <Link to="/tools">打开</Link>
          </div>
          {data.frequentTools.length === 0 ? (
            <p className="muted">暂无使用记录</p>
          ) : (
            <ul className="plain-list">
              {data.frequentTools.map((t) => (
                <li key={t.tool}>
                  <Link to={`/tools?tool=${encodeURIComponent(t.tool)}`}>
                    {TOOL_LABEL[t.tool] || t.tool}
                  </Link>
                  <span className="muted"> ×{t.count}</span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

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
