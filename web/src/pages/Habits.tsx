import { useCallback, useEffect, useState } from 'react'
import {
  checkHabit,
  createHabit,
  deleteHabit,
  habitCalendar,
  habitStats,
  listHabits,
  updateHabit,
  type Habit,
  type HabitCalendarDay,
  type HabitStats,
} from '../api/habit'
import Calendar from '../components/Calendar'
import { fetchDashboard } from '../api/memo'

function todayStr() {
  const d = new Date()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

function monthStr(d = new Date()) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

export default function HabitsPage() {
  const [list, setList] = useState<Habit[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [name, setName] = useState('')
  const [target, setTarget] = useState('1')
  const [selected, setSelected] = useState<number | null>(null)
  const [calMonth, setCalMonth] = useState(monthStr())
  const [cal, setCal] = useState<HabitCalendarDay[]>([])
  const [stats, setStats] = useState<HabitStats | null>(null)
  const [busy, setBusy] = useState(false)
  const [doneToday, setDoneToday] = useState<Set<number>>(new Set())

  const refresh = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [data, dash] = await Promise.all([listHabits(), fetchDashboard()])
      setList(data.list)
      setDoneToday(
        new Set((dash.habitsToday || []).filter((h) => h.done).map((h) => h.habit.id)),
      )
      if (selected == null && data.list.length > 0) {
        setSelected(data.list[0].id)
      }
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [selected])

  useEffect(() => {
    void refresh()
  }, [refresh])

  useEffect(() => {
    if (selected == null) {
      setCal([])
      setStats(null)
      return
    }
    let cancelled = false
    Promise.all([habitCalendar(calMonth, selected), habitStats(selected, 30)])
      .then(([c, s]) => {
        if (!cancelled) {
          setCal(c.list)
          setStats(s)
        }
      })
      .catch((e: Error) => {
        if (!cancelled) setError(e.message || '加载统计失败')
      })
    return () => {
      cancelled = true
    }
  }, [selected, calMonth])

  async function onCreate(e: React.FormEvent) {
    e.preventDefault()
    if (!name.trim()) return
    setBusy(true)
    try {
      await createHabit({ name: name.trim(), target: Number(target) || 1, freq: 'daily' })
      setName('')
      setTarget('1')
      await refresh()
    } catch (err) {
      setError((err as Error).message || '创建失败')
    } finally {
      setBusy(false)
    }
  }

  async function toggleEnabled(h: Habit) {
    setBusy(true)
    try {
      await updateHabit(h.id, { enabled: h.enabled === 1 ? 0 : 1 })
      await refresh()
    } catch (err) {
      setError((err as Error).message || '更新失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(id: number) {
    if (!confirm('确定删除该习惯？')) return
    setBusy(true)
    try {
      await deleteHabit(id)
      if (selected === id) setSelected(null)
      await refresh()
    } catch (err) {
      setError((err as Error).message || '删除失败')
    } finally {
      setBusy(false)
    }
  }

  async function quickCheck(id: number) {
    if (doneToday.has(id)) return
    setBusy(true)
    try {
      await checkHabit(id, { day: todayStr() })
      setDoneToday((prev) => new Set(prev).add(id))
      if (selected === id) {
        const [c, s] = await Promise.all([habitCalendar(calMonth, id), habitStats(id, 30)])
        setCal(c.list)
        setStats(s)
      }
    } catch (err) {
      setError((err as Error).message || '打卡失败')
    } finally {
      setBusy(false)
    }
  }

  const selectedHabit = list.find((h) => h.id === selected) || null

  return (
    <div className="stack life-page habits-page">
      <header className="page-head">
        <h1>习惯</h1>
        <p className="muted">管理习惯与打卡统计 · 打卡后当日不可撤销</p>
      </header>

      {error ? <p className="error">错误：{error}</p> : null}

      <section className="panel life-compose">
        <h2>新建习惯</h2>
        <p className="muted habit-tip">每日目标为完成次数；今日点「打卡」即记为完成，不可再点、不可撤销。</p>
        <form className="life-form" onSubmit={onCreate}>
          <div className="life-form-grid">
            <label className="field-inline life-grow">
              <span>名称</span>
              <input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="如：晨跑"
                disabled={busy}
              />
            </label>
            <label className="field-inline">
              <span>每日目标</span>
              <input
                value={target}
                onChange={(e) => setTarget(e.target.value)}
                placeholder="次数"
                inputMode="numeric"
                disabled={busy}
              />
            </label>
          </div>
          <div className="actions">
            <button type="submit" disabled={busy || !name.trim()}>
              添加
            </button>
          </div>
        </form>
      </section>

      <div className="life-split">
        <section className="panel life-list-panel">
          <h2>习惯列表</h2>
          {loading ? (
            <p className="muted">加载中…</p>
          ) : list.length === 0 ? (
            <p className="muted">还没有习惯，先添加一个</p>
          ) : (
            <ul className="life-card-list">
              {list.map((h) => (
                <li
                  key={h.id}
                  className={selected === h.id ? 'life-card selected' : 'life-card'}
                >
                  <button
                    type="button"
                    className="life-card-main"
                    onClick={() => setSelected(h.id)}
                  >
                    <span className={`life-card-icon ${h.enabled === 1 ? 'ok' : 'off'}`}>
                      {h.enabled === 1 ? '✓' : '–'}
                    </span>
                    <span className="life-card-body">
                      <strong>
                        {h.name}
                        {h.enabled !== 1 ? <span className="muted"> · 已停用</span> : null}
                      </strong>
                      <span className="muted">目标 {h.target}/日</span>
                    </span>
                  </button>
                  <div className="life-card-actions">
                    <button
                      type="button"
                      className="ghost"
                      disabled={busy || doneToday.has(h.id) || h.enabled !== 1}
                      title={
                        doneToday.has(h.id)
                          ? '今日已打卡'
                          : h.enabled !== 1
                            ? '已停用'
                            : '完成今日打卡（不可撤销）'
                      }
                      onClick={() => void quickCheck(h.id)}
                    >
                      {doneToday.has(h.id) ? '已打卡' : '打卡'}
                    </button>
                    <button type="button" className="ghost" disabled={busy} onClick={() => void toggleEnabled(h)}>
                      {h.enabled === 1 ? '停用' : '启用'}
                    </button>
                    <button type="button" className="ghost danger-text" disabled={busy} onClick={() => void onDelete(h.id)}>
                      删除
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="panel life-detail-panel">
          <div className="section-head">
            <h2>月历 / 完成率</h2>
          </div>
          {selected == null || !selectedHabit ? (
            <p className="muted">选择左侧习惯查看</p>
          ) : (
            <>
              {stats ? (
                <div className="life-kpis">
                  <div className="life-kpi">
                    <span className="life-kpi-label">应打</span>
                    <strong>{stats.dueDays}</strong>
                  </div>
                  <div className="life-kpi ok">
                    <span className="life-kpi-label">完成</span>
                    <strong>{stats.completedDays}</strong>
                  </div>
                  <div className="life-kpi accent">
                    <span className="life-kpi-label">完成率</span>
                    <strong>{(stats.rate * 100).toFixed(0)}%</strong>
                  </div>
                </div>
              ) : null}
              <p className="muted life-detail-hint">
                {selectedHabit.name} · 近 {stats?.days ?? 30} 日 · 点标题可切换年月
              </p>
              <Calendar
                mode="view"
                viewMonth={calMonth}
                onViewMonthChange={setCalMonth}
                marks={Object.fromEntries(cal.map((d) => [d.day, d.count]))}
                showHint={false}
              />
            </>
          )}
        </section>
      </div>
    </div>
  )
}
