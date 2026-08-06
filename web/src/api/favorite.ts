import { apiGet, apiSend } from './client'

export type Favorite = {
  id: number
  source: string
  url: string
  title: string
  coverUrl: string
  note: string
  isStarred: number
  createdAt: string
  updatedAt: string
}

export type ListResult<T> = { list: T[]; hasMore: boolean }

export function listFavorites(params?: { cursor?: number; source?: string; q?: string }) {
  const sp = new URLSearchParams()
  if (params?.cursor) sp.set('cursor', String(params.cursor))
  if (params?.source) sp.set('source', params.source)
  if (params?.q) sp.set('q', params.q)
  const q = sp.toString()
  return apiGet<ListResult<Favorite>>(`/api/favorites${q ? `?${q}` : ''}`)
}

export function captureFavorite(raw: string) {
  return apiSend<Favorite>('/api/favorites/capture', 'POST', { raw })
}

export function updateFavorite(
  id: number,
  payload: Partial<{ title: string; note: string; url: string; isStarred: number }>,
) {
  return apiSend<Favorite>(`/api/favorites/${id}`, 'PATCH', payload)
}

export function deleteFavorite(id: number) {
  return apiSend<{ ok: boolean }>(`/api/favorites/${id}`, 'DELETE')
}
