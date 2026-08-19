import { apiGet, apiSend } from './client'

export type Tag = { id: number; name: string }

export type MemoFolder = {
  id: number
  parentId: number
  name: string
  sort: number
}

export type Memo = {
  id: number
  folderId: number
  title: string
  body: string
  isTodo: number
  isDone: number
  isPinned: number
  createdAt: string
  updatedAt: string
  tags?: Tag[]
}

export type ListResult<T> = { list: T[]; hasMore: boolean }

export type FavoriteBrief = {
  id: number
  source: string
  url: string
  title: string
  summary?: string
}

export type HabitTodayBrief = {
  habit: { id: number; name: string; target: number; icon?: string }
  count: number
  done: boolean
  streak: number
  dueToday: boolean
}

export type AnniversarySoonBrief = {
  anniversary: { id: number; title: string; cycle: string }
  nextOn: string
  daysLeft: number
}

export type Dashboard = {
  todos: Memo[]
  recentMemos: Memo[]
  recentFavorites: FavoriteBrief[]
  frequentTools: { tool: string; count: number }[]
  habitsToday?: HabitTodayBrief[]
  anniversariesSoon?: AnniversarySoonBrief[]
  ledgerMonthBrief?: { month: string; income: number; expense: number }
}

export function fetchDashboard() {
  return apiGet<Dashboard>('/api/dashboard')
}

export function listMemos(opts?: { cursor?: number; folderId?: number | null }) {
  const params = new URLSearchParams()
  if (opts?.cursor) params.set('cursor', String(opts.cursor))
  if (opts && 'folderId' in opts && opts.folderId !== undefined && opts.folderId !== null) {
    params.set('folderId', String(opts.folderId))
  }
  const q = params.toString()
  return apiGet<ListResult<Memo>>(`/api/memos${q ? `?${q}` : ''}`)
}

export function searchMemos(q: string, cursor?: number) {
  const params = new URLSearchParams()
  params.set('q', q)
  if (cursor) params.set('cursor', String(cursor))
  return apiGet<ListResult<Memo>>(`/api/memos/search?${params.toString()}`)
}

export function getMemo(id: number) {
  return apiGet<Memo>(`/api/memos/${id}`)
}

export function createMemo(payload: {
  title: string
  body: string
  isTodo?: number
  isDone?: number
  isPinned?: number
  folderId?: number
  tagNames?: string[]
}) {
  return apiSend<Memo>('/api/memos', 'POST', payload)
}

export function updateMemo(
  id: number,
  payload: Partial<{
    title: string
    body: string
    isTodo: number
    isDone: number
    isPinned: number
    folderId: number
    tagNames: string[]
  }>,
) {
  return apiSend<Memo>(`/api/memos/${id}`, 'PATCH', payload)
}

export function deleteMemo(id: number) {
  return apiSend<{ ok: boolean }>(`/api/memos/${id}`, 'DELETE')
}

export function listMemoFolders() {
  return apiGet<{ list: MemoFolder[] }>('/api/memo-folders')
}

export function createMemoFolder(payload: { name: string; parentId?: number; sort?: number }) {
  return apiSend<MemoFolder>('/api/memo-folders', 'POST', {
    name: payload.name,
    parentId: payload.parentId ?? 0,
    sort: payload.sort ?? 0,
  })
}

export function updateMemoFolder(
  id: number,
  payload: Partial<{ name: string; parentId: number; sort: number }>,
) {
  return apiSend<MemoFolder>(`/api/memo-folders/${id}`, 'PATCH', payload)
}

export function deleteMemoFolder(id: number) {
  return apiSend<{ ok: boolean }>(`/api/memo-folders/${id}`, 'DELETE')
}
