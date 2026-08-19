import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import Calendar, { type CalendarMode } from './Calendar'

type Props = {
  mode: Extract<CalendarMode, 'day' | 'month'>
  value: string
  onChange: (value: string) => void
  disabled?: boolean
  placeholder?: string
  className?: string
}

type PanelPos = { top: number; left: number }

const PANEL_WIDTH_PX = 264 // ~16.5rem
const PANEL_HEIGHT_PX = 320

function formatLabel(mode: 'day' | 'month', value: string) {
  if (!value) return ''
  if (mode === 'month' && /^\d{4}-\d{2}$/.test(value)) {
    const [y, m] = value.split('-')
    return `${y}年${Number(m)}月`
  }
  if (mode === 'day' && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
    const [y, m, d] = value.split('-')
    return `${y}年${Number(m)}月${Number(d)}日`
  }
  return value
}

/** 触发器 + 弹出统一 Calendar，用于表单/页头紧凑场景 */
export default function CalendarField({
  mode,
  value,
  onChange,
  disabled,
  placeholder,
  className,
}: Props) {
  const [open, setOpen] = useState(false)
  const [pos, setPos] = useState<PanelPos | null>(null)
  const rootRef = useRef<HTMLDivElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)
  const panelId = useId()
  const label =
    formatLabel(mode, value) ||
    placeholder ||
    (mode === 'month' ? '选择月份' : '选择日期')

  useLayoutEffect(() => {
    if (!open) {
      setPos(null)
      return
    }
    function place() {
      const el = rootRef.current
      if (!el) return
      const rect = el.getBoundingClientRect()
      const gap = 4
      let top = rect.bottom + gap
      let left = rect.left
      const panelH = panelRef.current?.offsetHeight || PANEL_HEIGHT_PX
      const panelW = panelRef.current?.offsetWidth || PANEL_WIDTH_PX

      if (top + panelH > window.innerHeight - 8 && rect.top - gap - panelH >= 8) {
        top = rect.top - gap - panelH
      }
      if (left + panelW > window.innerWidth - 8) {
        left = Math.max(8, window.innerWidth - panelW - 8)
      }
      if (left < 8) left = 8
      setPos({ top, left })
    }
    place()
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    function onDoc(e: MouseEvent) {
      const t = e.target as Node
      if (rootRef.current?.contains(t) || panelRef.current?.contains(t)) return
      setOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onDoc)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDoc)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div
      className={`cal-field${open ? ' open' : ''}${disabled ? ' disabled' : ''}${className ? ` ${className}` : ''}`}
      ref={rootRef}
    >
      <button
        type="button"
        className="cal-field-trigger"
        disabled={disabled}
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-controls={panelId}
        onClick={() => setOpen((v) => !v)}
      >
        <span className={value ? 'cal-field-value' : 'cal-field-placeholder'}>{label}</span>
        <span className="cal-field-caret" aria-hidden="true" />
      </button>
      {open
        ? createPortal(
            <div
              id={panelId}
              ref={panelRef}
              className="cal-field-panel cal-field-panel-portal"
              role="dialog"
              style={pos ? { top: pos.top, left: pos.left } : { visibility: 'hidden', top: 0, left: 0 }}
            >
              <Calendar
                mode={mode}
                value={value}
                disabled={disabled}
                showHint={false}
                onChange={(next) => {
                  onChange(next)
                  setOpen(false)
                }}
              />
            </div>,
            document.body,
          )
        : null}
    </div>
  )
}
