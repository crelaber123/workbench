import { apiGet, apiSend } from './client'

export type Habit = {
  id: number
  name: string
  icon: string
  freq: string
  weekdays: number
  target: number
  sort: number
  enabled: number
  note: string
  createdAt?: string
  updatedAt?: string
}

export type HabitTodayItem = {
  habit: Habit
  count: number
  done: boolean
  streak: number
  dueToday: boolean
}

export type HabitCalendarDay = { day: string; count: number }

export type HabitStats = {
  days: number
  dueDays: number
  completedDays: number
  rate: number
}

export function listHabits(enabledOnly?: boolean) {
  const q = enabledOnly ? '?enabled=1' : ''
  return apiGet<{ list: Habit[] }>(`/api/habits${q}`)
}

export function createHabit(payload: Partial<Habit> & { name: string }) {
  return apiSend<Habit>('/api/habits', 'POST', payload)
}

export function updateHabit(id: number, payload: Partial<Habit>) {
  return apiSend<Habit>(`/api/habits/${id}`, 'PATCH', payload)
}

export function deleteHabit(id: number) {
  return apiSend<{ ok: boolean }>(`/api/habits/${id}`, 'DELETE')
}

export function checkHabit(id: number, payload?: { day?: string; count?: number }) {
  return apiSend<HabitTodayItem>(`/api/habits/${id}/check`, 'POST', payload || {})
}

export function uncheckHabit(id: number, day?: string) {
  return apiSend<{ ok: boolean }>(`/api/habits/${id}/uncheck`, 'POST', day ? { day } : {})
}

export function habitCalendar(month: string, habitId?: number) {
  const params = new URLSearchParams({ month })
  if (habitId) params.set('habitId', String(habitId))
  return apiGet<{ list: HabitCalendarDay[] }>(`/api/habits/calendar?${params}`)
}

export function habitStats(id: number, days = 30) {
  return apiGet<HabitStats>(`/api/habits/${id}/stats?days=${days}`)
}
