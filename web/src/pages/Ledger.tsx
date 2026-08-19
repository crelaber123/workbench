import { useCallback, useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import {
  createLedgerCategory,
  createLedgerEntry,
  deleteLedgerCategory,
  deleteLedgerEntry,
  formatYuan,
  ledgerSummary,
  listLedgerCategories,
  listLedgerEntries,
  updateLedgerCategory,
  type LedgerCategory,
  type LedgerEntry,
  type LedgerSummary,
} from '../api/ledger'
import LedgerCharts from '../components/LedgerCharts'
import ThemeSelect from '../components/ThemeSelect'
import CalendarField from '../components/CalendarField'

function monthStr(d = new Date()) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

function todayStr() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function dateOnly(s: string) {
  return (s || '').slice(0, 10)
}

export default function LedgerPage() {
  const [month, setMonth] = useState(monthStr())
  const [categories, setCategories] = useState<LedgerCategory[]>([])
  const [list, setList] = useState<LedgerEntry[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [summary, setSummary] = useState<LedgerSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showCats, setShowCats] = useState(false)

  const [kind, setKind] = useState('expense')
  const [amountYuan, setAmountYuan] = useState('')
  const [categoryId, setCategoryId] = useState(0)
  const [occurredOn, setOccurredOn] = useState(todayStr())
  const [note, setNote] = useState('')

  const [catKind, setCatKind] = useState('expense')
  const [catName, setCatName] = useState('')
  const [editCatId, setEditCatId] = useState<number | null>(null)
  const [editCatName, setEditCatName] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [cats, entries, sum] = await Promise.all([
        listLedgerCategories(),
        listLedgerEntries({ month }),
        ledgerSummary(month),
      ])
      setCategories(cats.list)
      setList(entries.list)
      setHasMore(entries.hasMore)
      setSummary(sum)
    } catch (e) {
      setError((e as Error).message || '加载失败')
    } finally {
      setLoading(false)
    }
  }, [month])

  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    const forKind = categories.filter((c) => c.kind === kind)
    if (forKind.length && !forKind.some((c) => c.id === categoryId)) {
      setCategoryId(forKind[0].id)
    }
  }, [kind, categories, categoryId])

  useEffect(() => {
    if (!showCats) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setShowCats(false)
    }
    document.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      document.removeEventListener('keydown', onKey)
    }
  }, [showCats])

  async function onCreate(e: React.FormEvent) {
    e.preventDefault()
    const yuan = Number(amountYuan)
    if (!yuan || yuan <= 0 || !categoryId) return
    setBusy(true)
    try {
      await createLedgerEntry({
        kind,
        amount: Math.round(yuan * 100),
        categoryId,
        occurredOn,
        note,
      })
      setAmountYuan('')
      setNote('')
      await load()
    } catch (err) {
      setError((err as Error).message || '记账失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(id: number) {
    if (!confirm('删除这笔流水？')) return
    setBusy(true)
    try {
      await deleteLedgerEntry(id)
      await load()
    } catch (err) {
      setError((err as Error).message || '删除失败')
    } finally {
      setBusy(false)
    }
  }

  async function loadMore() {
    if (!list.length) return
    setBusy(true)
    try {
      const data = await listLedgerEntries({ month, cursor: list[list.length - 1].id })
      setList((prev) => prev.concat(data.list))
      setHasMore(data.hasMore)
    } catch (err) {
      setError((err as Error).message || '加载失败')
    } finally {
      setBusy(false)
    }
  }

  async function onCreateCategory(e: React.FormEvent) {
    e.preventDefault()
    const name = catName.trim()
    if (!name) return
    setBusy(true)
    try {
      const created = await createLedgerCategory({ kind: catKind, name })
      setCatName('')
      await load()
      if (created.kind === kind) setCategoryId(created.id)
    } catch (err) {
      setError((err as Error).message || '创建分类失败')
    } finally {
      setBusy(false)
    }
  }

  async function onSaveCategory(id: number) {
    const name = editCatName.trim()
    if (!name) return
    setBusy(true)
    try {
      await updateLedgerCategory(id, { name })
      setEditCatId(null)
      setEditCatName('')
      await load()
    } catch (err) {
      setError((err as Error).message || '更新分类失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDeleteCategory(id: number) {
    if (!confirm('删除该分类？仍有流水的分类无法删除。')) return
    setBusy(true)
    try {
      await deleteLedgerCategory(id)
      if (editCatId === id) {
        setEditCatId(null)
        setEditCatName('')
      }
      await load()
    } catch (err) {
      setError((err as Error).message || '删除分类失败')
    } finally {
      setBusy(false)
    }
  }

  function closeCats() {
    setShowCats(false)
    setEditCatId(null)
    setEditCatName('')
  }

  const kindCats = categories.filter((c) => c.kind === kind)
  const manageCats = categories.filter((c) => c.kind === catKind)

  return (
    <div className="stack ledger-page">
      <header className="page-head ledger-head">
        <div>
          <h1>记账</h1>
          <p className="muted">流水为主 · 金额以元输入</p>
        </div>
        <div className="ledger-head-actions">
          <CalendarField mode="month" value={month} onChange={setMonth} placeholder="选择月份" />
          <button type="button" className="ghost" onClick={() => setShowCats(true)}>
            管理分类
          </button>
        </div>
      </header>

      {error ? <p className="error">错误：{error}</p> : null}

      <section className="panel ledger-summary">
        <div className="section-head">
          <h2>本月概览</h2>
        </div>
        {summary ? (
          <>
            <div className="ledger-kpis">
              <div className="ledger-kpi income">
                <span className="ledger-kpi-label">收入</span>
                <strong>¥{formatYuan(summary.income)}</strong>
              </div>
              <div className="ledger-kpi expense">
                <span className="ledger-kpi-label">支出</span>
                <strong>¥{formatYuan(summary.expense)}</strong>
              </div>
              <div className="ledger-kpi balance">
                <span className="ledger-kpi-label">结余</span>
                <strong>¥{formatYuan(summary.balance)}</strong>
              </div>
            </div>
            <LedgerCharts summary={summary} />
          </>
        ) : loading ? (
          <p className="muted">加载中…</p>
        ) : null}
      </section>

      <div className="ledger-main">
        <section className="panel ledger-compose">
          <h2>记一笔</h2>
          <form className="ledger-form" onSubmit={onCreate}>
            <div className="seg-control ledger-kind" role="group" aria-label="收支类型">
              <button
                type="button"
                className={kind === 'expense' ? 'seg active expense' : 'seg'}
                onClick={() => setKind('expense')}
                disabled={busy}
              >
                支出
              </button>
              <button
                type="button"
                className={kind === 'income' ? 'seg active income' : 'seg'}
                onClick={() => setKind('income')}
                disabled={busy}
              >
                收入
              </button>
            </div>
            <div className="ledger-form-grid">
              <label className="field-inline">
                <span>金额</span>
                <input
                  value={amountYuan}
                  onChange={(e) => setAmountYuan(e.target.value)}
                  placeholder="元"
                  inputMode="decimal"
                  disabled={busy}
                />
              </label>
              <div className="field-inline">
                <span>分类</span>
                <ThemeSelect
                  value={categoryId}
                  options={kindCats.map((c) => ({ value: c.id, label: c.name }))}
                  onChange={setCategoryId}
                  disabled={busy}
                  emptyText={kind === 'expense' ? '暂无支出分类' : '暂无收入分类'}
                  placeholder="选择分类"
                  actionLabel={kind === 'expense' ? '添加支出分类' : '添加收入分类'}
                  onAction={() => {
                    setCatKind(kind)
                    setShowCats(true)
                  }}
                />
              </div>
              <div className="field-inline">
                <span>日期</span>
                <CalendarField
                  mode="day"
                  value={occurredOn}
                  onChange={setOccurredOn}
                  disabled={busy}
                  placeholder="选择日期"
                />
              </div>
              <label className="field-inline ledger-note">
                <span>备注</span>
                <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="可选" disabled={busy} />
              </label>
            </div>
            <div className="actions">
              <button type="submit" disabled={busy || !amountYuan || !categoryId}>
                保存
              </button>
              {kindCats.length === 0 ? (
                <button type="button" className="ghost" onClick={() => setShowCats(true)}>
                  去添加分类
                </button>
              ) : null}
            </div>
          </form>
        </section>

        <section className="panel ledger-list-panel">
          <h2>流水</h2>
          {loading ? (
            <p className="muted">加载中…</p>
          ) : list.length === 0 ? (
            <p className="muted">本月暂无流水</p>
          ) : (
            <>
              <ul className="ledger-list">
                {list.map((e) => (
                  <li key={e.id} className="ledger-item">
                    <div className={`ledger-item-icon ${e.kind === 'income' ? 'income' : 'expense'}`}>
                      {e.kind === 'income' ? '＋' : '－'}
                    </div>
                    <div className="ledger-item-main">
                      <div className="ledger-item-top">
                        <strong className={e.kind === 'income' ? 'amt-income' : 'amt-expense'}>
                          {e.kind === 'income' ? '+' : '-'}¥{formatYuan(e.amount)}
                        </strong>
                        <span className="ledger-item-date">{dateOnly(e.occurredOn)}</span>
                      </div>
                      <div className="ledger-item-meta">
                        <span className="ledger-cat">{e.category?.name || '分类'}</span>
                        {e.note ? <span className="muted">{e.note}</span> : null}
                      </div>
                    </div>
                    <button type="button" className="ghost ledger-del" disabled={busy} onClick={() => void onDelete(e.id)}>
                      删除
                    </button>
                  </li>
                ))}
              </ul>
              {hasMore ? (
                <div className="actions" style={{ marginTop: '0.75rem' }}>
                  <button type="button" className="ghost" disabled={busy} onClick={() => void loadMore()}>
                    加载更多
                  </button>
                </div>
              ) : null}
            </>
          )}
        </section>
      </div>

      {showCats
        ? createPortal(
            <div className="drawer-backdrop" role="presentation" onClick={closeCats}>
              <aside
                className="drawer-panel drawer-right"
                role="dialog"
                aria-modal="true"
                aria-label="分类管理"
                onClick={(e) => e.stopPropagation()}
              >
                <div className="drawer-head">
                  <h2>分类管理</h2>
                  <button type="button" className="ghost drawer-close" onClick={closeCats} aria-label="关闭">
                    关闭
                  </button>
                </div>
                <div className="drawer-body">
                  <div className="seg-control" role="group" aria-label="分类类型">
                    <button
                      type="button"
                      className={catKind === 'expense' ? 'seg active expense' : 'seg'}
                      onClick={() => setCatKind('expense')}
                      disabled={busy}
                    >
                      支出
                    </button>
                    <button
                      type="button"
                      className={catKind === 'income' ? 'seg active income' : 'seg'}
                      onClick={() => setCatKind('income')}
                      disabled={busy}
                    >
                      收入
                    </button>
                  </div>
                  <form className="ledger-cat-form" onSubmit={onCreateCategory}>
                    <input
                      value={catName}
                      onChange={(e) => setCatName(e.target.value)}
                      placeholder={`新${catKind === 'income' ? '收入' : '支出'}分类名称`}
                      disabled={busy}
                    />
                    <button type="submit" disabled={busy || !catName.trim()}>
                      添加
                    </button>
                  </form>
                  {manageCats.length === 0 ? (
                    <p className="muted">暂无分类</p>
                  ) : (
                    <ul className="ledger-cat-list">
                      {manageCats.map((c) => (
                        <li key={c.id} className="ledger-cat-item">
                          {editCatId === c.id ? (
                            <>
                              <input
                                value={editCatName}
                                onChange={(e) => setEditCatName(e.target.value)}
                                disabled={busy}
                                autoFocus
                              />
                              <div className="row-actions row-actions-inline">
                                <button
                                  type="button"
                                  disabled={busy || !editCatName.trim()}
                                  onClick={() => void onSaveCategory(c.id)}
                                >
                                  保存
                                </button>
                                <button
                                  type="button"
                                  className="ghost"
                                  disabled={busy}
                                  onClick={() => {
                                    setEditCatId(null)
                                    setEditCatName('')
                                  }}
                                >
                                  取消
                                </button>
                              </div>
                            </>
                          ) : (
                            <>
                              <span className="ledger-cat-name">{c.name}</span>
                              <div className="row-actions row-actions-inline">
                                <button
                                  type="button"
                                  className="ghost"
                                  disabled={busy}
                                  onClick={() => {
                                    setEditCatId(c.id)
                                    setEditCatName(c.name)
                                  }}
                                >
                                  重命名
                                </button>
                                <button
                                  type="button"
                                  className="ghost"
                                  disabled={busy}
                                  onClick={() => void onDeleteCategory(c.id)}
                                >
                                  删除
                                </button>
                              </div>
                            </>
                          )}
                        </li>
                      ))}
                    </ul>
                  )}
                </div>
              </aside>
            </div>,
            document.body,
          )
        : null}
    </div>
  )
}
