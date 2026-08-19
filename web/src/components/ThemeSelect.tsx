import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

export type ThemeSelectOption<T extends string | number = string | number> = {
  value: T
  label: ReactNode
}

type Props<T extends string | number> = {
  value: T
  options: ThemeSelectOption<T>[]
  onChange: (value: T) => void
  disabled?: boolean
  placeholder?: string
  emptyText?: string
  className?: string
  /** 下拉底部快捷操作，如「添加分类」 */
  actionLabel?: string
  onAction?: () => void
}

type MenuPos = { top: number; left: number; width: number }

export default function ThemeSelect<T extends string | number>({
  value,
  options,
  onChange,
  disabled,
  placeholder = '请选择',
  emptyText = '暂无选项',
  className,
  actionLabel,
  onAction,
}: Props<T>) {
  const [open, setOpen] = useState(false)
  const [pos, setPos] = useState<MenuPos | null>(null)
  const rootRef = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const listId = useId()
  const selected = options.find((o) => o.value === value)
  const canOpen = !disabled && (options.length > 0 || Boolean(onAction))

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
      const menuH = menuRef.current?.offsetHeight || 280
      let top = rect.bottom + gap
      if (top + menuH > window.innerHeight - 8 && rect.top - gap - menuH >= 8) {
        top = rect.top - gap - menuH
      }
      setPos({ top, left: rect.left, width: Math.max(rect.width, 140) })
    }
    place()
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [open, options.length])

  useEffect(() => {
    if (!open) return
    function onDoc(e: MouseEvent) {
      const t = e.target as Node
      if (rootRef.current?.contains(t) || menuRef.current?.contains(t)) return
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

  useEffect(() => {
    setOpen(false)
  }, [value])

  return (
    <div
      className={`theme-select${open ? ' open' : ''}${disabled ? ' disabled' : ''}${className ? ` ${className}` : ''}`}
      ref={rootRef}
    >
      <button
        type="button"
        className="theme-select-trigger"
        disabled={!canOpen}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        onClick={() => setOpen((v) => !v)}
      >
        <span className={selected ? 'theme-select-value' : 'theme-select-placeholder'}>
          {selected ? selected.label : options.length === 0 ? emptyText : placeholder}
        </span>
        <span className="theme-select-caret" aria-hidden="true" />
      </button>
      {open
        ? createPortal(
            <div
              id={listId}
              ref={menuRef}
              className="theme-select-menu theme-select-menu-portal"
              role="listbox"
              style={
                pos
                  ? { top: pos.top, left: pos.left, width: pos.width }
                  : { visibility: 'hidden', top: 0, left: 0, width: 160 }
              }
            >
              {options.length === 0 ? <p className="theme-select-empty muted">{emptyText}</p> : null}
              {options.length > 0 ? (
                <ul className="theme-select-options">
                  {options.map((o) => (
                    <li key={String(o.value)} role="option" aria-selected={o.value === value}>
                      <button
                        type="button"
                        className={o.value === value ? 'theme-select-option selected' : 'theme-select-option'}
                        onClick={() => {
                          onChange(o.value)
                          setOpen(false)
                        }}
                      >
                        <span className="theme-select-option-label">{o.label}</span>
                        {o.value === value ? (
                          <span className="theme-select-option-check" aria-hidden="true">
                            ✓
                          </span>
                        ) : null}
                      </button>
                    </li>
                  ))}
                </ul>
              ) : null}
              {actionLabel && onAction ? (
                <button
                  type="button"
                  className="theme-select-action"
                  onClick={() => {
                    setOpen(false)
                    onAction()
                  }}
                >
                  <span className="theme-select-action-plus" aria-hidden="true">
                    ＋
                  </span>
                  {actionLabel}
                </button>
              ) : null}
            </div>,
            document.body,
          )
        : null}
    </div>
  )
}
