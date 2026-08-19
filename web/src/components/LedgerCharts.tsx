import { useEffect, useState } from 'react'
import { formatYuan } from '../api/ledger'
import type { LedgerSummary } from '../api/ledger'

type Props = {
  summary: LedgerSummary
}

function readThemeChartColors(): string[] {
  const root = getComputedStyle(document.documentElement)
  const pick = (name: string, fallback: string) => {
    const v = root.getPropertyValue(name).trim()
    return v || fallback
  }
  return [
    pick('--accent', '#0d8cff'),
    pick('--accent-deep', '#0662c2'),
    pick('--ok', '#0f9f6e'),
    pick('--glow-b', '#38bdb4'),
    pick('--danger', '#d64545'),
    pick('--ink-soft', '#5a6b7f'),
    pick('--nav-active-bar', '#4db3ff'),
    pick('--accent', '#0d8cff'),
  ]
}

function polar(cx: number, cy: number, r: number, angle: number) {
  const a = ((angle - 90) * Math.PI) / 180
  return { x: cx + r * Math.cos(a), y: cy + r * Math.sin(a) }
}

function arcPath(cx: number, cy: number, r: number, start: number, end: number) {
  const s = polar(cx, cy, r, end)
  const e = polar(cx, cy, r, start)
  const large = end - start > 180 ? 1 : 0
  return `M ${s.x} ${s.y} A ${r} ${r} 0 ${large} 0 ${e.x} ${e.y}`
}

export default function LedgerCharts({ summary }: Props) {
  const [palette, setPalette] = useState(readThemeChartColors)

  useEffect(() => {
    const sync = () => setPalette(readThemeChartColors())
    sync()
    window.addEventListener('workbench:theme', sync)
    return () => window.removeEventListener('workbench:theme', sync)
  }, [])

  const expenseCats = summary.byCategory.filter((c) => c.kind === 'expense' && c.total > 0)
  const expenseTotal = expenseCats.reduce((s, c) => s + c.total, 0)
  const maxBar = Math.max(summary.income, summary.expense, 1)

  const cx = 70
  const cy = 70
  const r = 52
  let angle = 0
  const slices =
    expenseTotal === 0
      ? []
      : expenseCats.map((c, i) => {
          const sweep = (c.total / expenseTotal) * 360
          const start = angle
          const end = angle + Math.max(sweep, 0.5)
          angle = end
          return {
            ...c,
            start,
            end: Math.min(end, 359.999),
            color: palette[i % palette.length],
          }
        })

  return (
    <div className="ledger-charts">
      <div className="ledger-chart-card">
        <h3 className="ledger-chart-title">支出分类</h3>
        {expenseTotal === 0 ? (
          <p className="muted ledger-chart-empty">本月暂无支出</p>
        ) : (
          <div className="ledger-donut-wrap">
            <svg className="ledger-donut" viewBox="0 0 140 140" aria-hidden="true">
              {slices.length === 1 ? (
                <circle cx={cx} cy={cy} r={r} fill="none" stroke={slices[0].color} strokeWidth="18" />
              ) : (
                slices.map((s) => (
                  <path
                    key={`${s.categoryId}-${s.name}`}
                    d={arcPath(cx, cy, r, s.start, s.end)}
                    fill="none"
                    stroke={s.color}
                    strokeWidth="18"
                    strokeLinecap="butt"
                  />
                ))
              )}
              <circle cx={cx} cy={cy} r="34" fill="var(--panel-solid)" />
              <text x={cx} y={cy - 4} textAnchor="middle" className="ledger-donut-label">
                支出
              </text>
              <text x={cx} y={cy + 14} textAnchor="middle" className="ledger-donut-amt">
                ¥{formatYuan(expenseTotal)}
              </text>
            </svg>
            <ul className="ledger-donut-legend">
              {slices.map((s) => (
                <li key={`${s.categoryId}-leg`}>
                  <span className="ledger-leg-swatch" style={{ background: s.color }} />
                  <span className="ledger-leg-name">{s.name || '未分类'}</span>
                  <span className="ledger-leg-amt">¥{formatYuan(s.total)}</span>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>

      <div className="ledger-chart-card">
        <h3 className="ledger-chart-title">收支对比</h3>
        <div className="ledger-bar-chart" role="img" aria-label="本月收支对比">
          <div className="ledger-bar-chart-row">
            <span className="ledger-bar-chart-label">收入</span>
            <div className="ledger-bar-chart-track">
              <div
                className="ledger-bar-chart-fill income"
                style={{ width: `${Math.max(4, (summary.income / maxBar) * 100)}%` }}
              />
            </div>
            <strong className="amt-income">¥{formatYuan(summary.income)}</strong>
          </div>
          <div className="ledger-bar-chart-row">
            <span className="ledger-bar-chart-label">支出</span>
            <div className="ledger-bar-chart-track">
              <div
                className="ledger-bar-chart-fill expense"
                style={{ width: `${Math.max(4, (summary.expense / maxBar) * 100)}%` }}
              />
            </div>
            <strong className="amt-expense">¥{formatYuan(summary.expense)}</strong>
          </div>
          <div className="ledger-bar-chart-row balance-row">
            <span className="ledger-bar-chart-label">结余</span>
            <div className="ledger-bar-chart-track thin">
              <div
                className={`ledger-bar-chart-fill ${summary.balance >= 0 ? 'income' : 'expense'}`}
                style={{
                  width: `${Math.max(4, (Math.abs(summary.balance) / maxBar) * 100)}%`,
                }}
              />
            </div>
            <strong className={summary.balance >= 0 ? 'amt-income' : 'amt-expense'}>
              ¥{formatYuan(summary.balance)}
            </strong>
          </div>
        </div>
      </div>
    </div>
  )
}
