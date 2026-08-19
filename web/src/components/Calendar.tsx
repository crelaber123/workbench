import { useEffect, useMemo, useState } from 'react'

const WEEKDAYS = ['一', '二', '三', '四', '五', '六', '日'] as const
const MONTHS = ['1月', '2月', '3月', '4月', '5月', '6月', '7月', '8月', '9月', '10月', '11月', '12月'] as const

export type CalendarMode = 'day' | 'month' | 'view'

type DayCell = {
  key: string
  day: number
  iso: string
  inMonth: boolean
}

function pad2(n: number) {
  return String(n).padStart(2, '0')
}

export function toIsoDay(y: number, m0: number, d: number) {
  return `${y}-${pad2(m0 + 1)}-${pad2(d)}`
}

export function toIsoMonth(y: number, m0: number) {
  return `${y}-${pad2(m0 + 1)}`
}

function parseDay(value: string | undefined, fallback: Date) {
  if (value && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
    const [ys, ms, ds] = value.split('-').map(Number)
    return { y: ys, m0: ms - 1, d: ds }
  }
  return { y: fallback.getFullYear(), m0: fallback.getMonth(), d: fallback.getDate() }
}

function parseMonth(value: string | undefined, fallback: Date) {
  if (value && /^\d{4}-\d{2}$/.test(value)) {
    const [ys, ms] = value.split('-').map(Number)
    return { y: ys, m0: ms - 1 }
  }
  if (value && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return parseDay(value, fallback)
  }
  return { y: fallback.getFullYear(), m0: fallback.getMonth() }
}

function buildDayCells(y: number, m0: number): DayCell[] {
  const first = new Date(y, m0, 1)
  const startPad = (first.getDay() + 6) % 7
  const daysInMonth = new Date(y, m0 + 1, 0).getDate()
  const prevDays = new Date(y, m0, 0).getDate()
  const cells: DayCell[] = []

  for (let i = 0; i < startPad; i++) {
    const day = prevDays - startPad + 1 + i
    const pm = m0 === 0 ? 11 : m0 - 1
    const py = m0 === 0 ? y - 1 : y
    cells.push({ key: `p-${day}`, day, iso: toIsoDay(py, pm, day), inMonth: false })
  }
  for (let day = 1; day <= daysInMonth; day++) {
    cells.push({ key: `c-${day}`, day, iso: toIsoDay(y, m0, day), inMonth: true })
  }
  let next = 1
  while (cells.length % 7 !== 0) {
    const nm = m0 === 11 ? 0 : m0 + 1
    const ny = m0 === 11 ? y + 1 : y
    cells.push({ key: `n-${next}`, day: next, iso: toIsoDay(ny, nm, next), inMonth: false })
    next += 1
  }
  while (cells.length < 42) {
    const last = cells[cells.length - 1]
    const d = new Date(last.iso + 'T12:00:00')
    d.setDate(d.getDate() + 1)
    cells.push({
      key: `x-${cells.length}`,
      day: d.getDate(),
      iso: toIsoDay(d.getFullYear(), d.getMonth(), d.getDate()),
      inMonth: false,
    })
  }
  return cells
}

function todayIso() {
  const d = new Date()
  return toIsoDay(d.getFullYear(), d.getMonth(), d.getDate())
}

function todayMonth() {
  const d = new Date()
  return toIsoMonth(d.getFullYear(), d.getMonth())
}

type Props = {
  mode: CalendarMode
  /** day: YYYY-MM-DD；month: YYYY-MM */
  value?: string
  onChange?: (value: string) => void
  disabled?: boolean
  /** 打卡热力等：日期 ISO → 次数 */
  marks?: Record<string, number>
  className?: string
  showHint?: boolean
  /** 仅 view：受控浏览月 YYYY-MM */
  viewMonth?: string
  onViewMonthChange?: (ym: string) => void
}

export default function Calendar({
  mode,
  value = '',
  onChange,
  disabled,
  marks,
  className,
  showHint = true,
  viewMonth,
  onViewMonthChange,
}: Props) {
  const now = useMemo(() => new Date(), [])
  const seed =
    mode === 'month'
      ? parseMonth(value || viewMonth, now)
      : parseMonth(value || viewMonth, now)

  const [viewY, setViewY] = useState(seed.y)
  const [viewM0, setViewM0] = useState(seed.m0)
  const [panel, setPanel] = useState<'days' | 'months'>(mode === 'month' ? 'months' : 'days')

  useEffect(() => {
    const next =
      mode === 'month'
        ? parseMonth(value || viewMonth, new Date())
        : parseMonth(value || viewMonth, new Date())
    setViewY(next.y)
    setViewM0(next.m0)
    if (mode === 'month') setPanel('months')
  }, [value, viewMonth, mode])

  function setView(y: number, m0: number) {
    setViewY(y)
    setViewM0(m0)
    const ym = toIsoMonth(y, m0)
    onViewMonthChange?.(ym)
  }

  function shift(delta: number) {
    if (panel === 'months') {
      setViewY((y) => y + delta)
      return
    }
    const d = new Date(viewY, viewM0 + delta, 1)
    setView(d.getFullYear(), d.getMonth())
  }

  const cells = useMemo(() => buildDayCells(viewY, viewM0), [viewY, viewM0])
  const today = todayIso()
  const thisMonth = todayMonth()
  const selectedMonth = mode === 'month' ? value || '' : toIsoMonth(viewY, viewM0)

  const title =
    panel === 'months' ? `${viewY}年` : `${viewY}年${viewM0 + 1}月`

  return (
    <div
      className={[
        'wb-cal',
        mode === 'view' ? 'wb-cal-view' : '',
        disabled ? 'disabled' : '',
        className || '',
      ]
        .filter(Boolean)
        .join(' ')}
    >
      <div className="wb-cal-head">
        <button
          type="button"
          className="ghost wb-cal-nav"
          disabled={disabled}
          onClick={() => shift(-1)}
          aria-label={panel === 'months' ? '上一年' : '上一月'}
        >
          ‹
        </button>
        <button
          type="button"
          className="wb-cal-title"
          disabled={disabled || mode === 'month'}
          onClick={() => {
            if (mode === 'month') return
            setPanel((p) => (p === 'days' ? 'months' : 'days'))
          }}
          title={mode === 'month' ? undefined : '点击切换年月'}
        >
          {title}
        </button>
        <button
          type="button"
          className="ghost wb-cal-nav"
          disabled={disabled}
          onClick={() => shift(1)}
          aria-label={panel === 'months' ? '下一年' : '下一月'}
        >
          ›
        </button>
      </div>

      {panel === 'months' ? (
        <div className="wb-cal-months">
          {MONTHS.map((label, m0) => {
            const ym = toIsoMonth(viewY, m0)
            const selected = selectedMonth === ym
            const isCurrent = thisMonth === ym
            return (
              <button
                key={ym}
                type="button"
                disabled={disabled}
                className={[
                  'wb-cal-month',
                  selected ? 'selected' : '',
                  isCurrent ? 'is-current' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
                onClick={() => {
                  if (mode === 'month') {
                    onChange?.(ym)
                    return
                  }
                  setView(viewY, m0)
                  setPanel('days')
                }}
              >
                {label}
              </button>
            )
          })}
        </div>
      ) : (
        <>
          <div className="wb-cal-weekdays">
            {WEEKDAYS.map((w) => (
              <span key={w}>{w}</span>
            ))}
          </div>
          <div className="wb-cal-days">
            {cells.map((c) => {
              const selected = mode === 'day' && value === c.iso
              const isToday = c.iso === today
              const mark = marks?.[c.iso] || 0
              const marked = mark > 0
              const cls = [
                'wb-cal-day',
                c.inMonth ? '' : 'muted-day',
                selected ? 'selected' : '',
                isToday ? 'is-today' : '',
                marked ? 'marked' : '',
                mark >= 2 ? 'marked-hot' : '',
                mode === 'view' ? 'static' : '',
              ]
                .filter(Boolean)
                .join(' ')
              const title = marked ? `${c.iso} · ${mark} 次` : c.iso
              if (mode === 'view') {
                return (
                  <span key={c.key} className={cls} title={title}>
                    <span className="wb-cal-day-num">{c.day}</span>
                    {marked ? <span className="wb-cal-dot" aria-hidden="true" /> : null}
                  </span>
                )
              }
              return (
                <button
                  key={c.key}
                  type="button"
                  disabled={disabled || !c.inMonth}
                  className={cls}
                  title={title}
                  onClick={() => {
                    if (c.inMonth) onChange?.(c.iso)
                  }}
                >
                  <span className="wb-cal-day-num">{c.day}</span>
                  {marked ? <span className="wb-cal-dot" aria-hidden="true" /> : null}
                </button>
              )
            })}
          </div>
        </>
      )}

      {showHint && mode !== 'view' ? (
        <p className="wb-cal-hint muted">
          {mode === 'month'
            ? value
              ? `已选 ${value}`
              : '选择月份'
            : value
              ? `已选 ${value}`
              : '点击日期选择 · 点标题可换月'}
        </p>
      ) : null}
    </div>
  )
}
