import { apiGet, apiSend } from './client'

export type Tag = { id: number; name: string }

export type Memo = {
  id: number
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
}

export type Dashboard = {
  todos: Memo[]
  recentFavorites: FavoriteBrief[]
  frequentTools: { tool: string; count: number }[]
}

export function fetchDashboard() {
  return apiGet<Dashboard>('/api/dashboard')
}

export function listMemos(cursor?: number) {
  const q = cursor ? `?cursor=${cursor}` : ''
  return apiGet<ListResult<Memo>>(`/api/memos${q}`)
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
    tagNames: string[]
  }>,
) {
  return apiSend<Memo>(`/api/memos/${id}`, 'PATCH', payload)
}

export function deleteMemo(id: number) {
  return apiSend<{ ok: boolean }>(`/api/memos/${id}`, 'DELETE')
}
