import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { fetchDashboard, type Dashboard } from '../api/memo'

export default function DashboardPage() {
  const [data, setData] = useState<Dashboard | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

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

  if (loading) return <p className="muted">加载中…</p>
  if (error) return <p className="error">错误：{error}</p>
  if (!data) return <p className="muted">暂无数据</p>

  return (
    <div className="stack">
      <header className="page-head">
        <h1>今日</h1>
        <p className="muted">待办 · 最近收藏 · 常用工具</p>
      </header>

      <section>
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

      <section>
        <div className="section-head">
          <h2>最近收藏</h2>
          <Link to="/favorites">全部</Link>
        </div>
        <p className="muted">收藏模块稍后接入</p>
      </section>

      <section>
        <div className="section-head">
          <h2>常用工具</h2>
          <Link to="/tools">打开</Link>
        </div>
        <p className="muted">工具统计稍后接入</p>
      </section>
    </div>
  )
}
