import { useEffect, useState } from 'react'
import Calendar, { toIsoMonth } from './Calendar'

function pad2(n: number) {
  return String(n).padStart(2, '0')
}

function formatTime(d: Date) {
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`
}

function formatDateParts(d: Date) {
  const week = ['日', '一', '二', '三', '四', '五', '六'][d.getDay()]
  return {
    ymd: `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`,
    week: `星期${week}`,
  }
}

export default function DashClockCalendar() {
  const [now, setNow] = useState(() => new Date())

  useEffect(() => {
    const id = window.setInterval(() => setNow(new Date()), 1000)
    return () => window.clearInterval(id)
  }, [])

  const dateParts = formatDateParts(now)
  const viewMonth = toIsoMonth(now.getFullYear(), now.getMonth())

  return (
    <section className="panel dash-clock dash-clock-merged" aria-label="时间与日历">
      <div className="dash-clock-top">
        <div className="dash-clock-meta">
          <p className="dash-clock-date">{dateParts.ymd}</p>
          <span className="dash-clock-week">{dateParts.week}</span>
        </div>
        <time className="dash-clock-digits" dateTime={now.toISOString()}>
          {formatTime(now)}
        </time>
      </div>
      <Calendar mode="view" viewMonth={viewMonth} showHint={false} className="dash-wb-cal" />
    </section>
  )
}
