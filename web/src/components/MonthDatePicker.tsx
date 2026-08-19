import Calendar from './Calendar'

type Props = {
  value: string
  onChange: (iso: string) => void
  disabled?: boolean
}

/** @deprecated 使用 Calendar；保留兼容纪念日等旧引用 */
export default function MonthDatePicker({ value, onChange, disabled }: Props) {
  return <Calendar mode="day" value={value} onChange={onChange} disabled={disabled} />
}
