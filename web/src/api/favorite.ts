import { apiGet, apiSend } from './client'

export type FavCategory = {
  id: number
  name: string
  sort: number
  createdAt: string
  updatedAt: string
}

export type FavTag = {
  id: number
  name: string
  createdAt: string
  updatedAt: string
}

export type Favorite = {
  id: number
  source: string
  categoryId: number
  url: string
  title: string
  summary: string
  coverUrl: string
  note: string
  isStarred: number
  createdAt: string
  updatedAt: string
  category?: FavCategory | null
  tags?: FavTag[]
}

export type ListResult<T> = { list: T[]; hasMore: boolean }

export function listFavorites(params?: {
  cursor?: number
  source?: string
  categoryId?: number
  tagId?: number
  q?: string
}) {
  const sp = new URLSearchParams()
  if (params?.cursor) sp.set('cursor', String(params.cursor))
  if (params?.source) sp.set('source', params.source)
  if (params?.categoryId) sp.set('categoryId', String(params.categoryId))
  if (params?.tagId) sp.set('tagId', String(params.tagId))
  if (params?.q) sp.set('q', params.q)
  const q = sp.toString()
  return apiGet<ListResult<Favorite>>(`/api/favorites${q ? `?${q}` : ''}`)
}

export function captureFavorite(raw: string) {
  return apiSend<Favorite>('/api/favorites/capture', 'POST', { raw })
}

export function refreshFavorite(id: number) {
  return apiSend<Favorite>(`/api/favorites/${id}/refresh`, 'POST', {})
}

export function updateFavorite(
  id: number,
  payload: Partial<{
    title: string
    summary: string
    note: string
    url: string
    isStarred: number
    categoryId: number
    tagIds: number[]
    setTags: boolean
  }>,
) {
  return apiSend<Favorite>(`/api/favorites/${id}`, 'PATCH', payload)
}

export function deleteFavorite(id: number) {
  return apiSend<{ ok: boolean }>(`/api/favorites/${id}`, 'DELETE')
}

export type FavoritePreview = {
  id: number
  source: string
  url: string
  finalUrl: string
  title: string
  coverUrl: string
  html: string
  text: string
}

export function previewFavorite(id: number) {
  return apiGet<FavoritePreview>(`/api/favorites/${id}/preview`)
}

export function listFavCategories() {
  return apiGet<{ list: FavCategory[] }>('/api/fav-categories')
}

export function createFavCategory(name: string, sort = 0) {
  return apiSend<FavCategory>('/api/fav-categories', 'POST', { name, sort })
}

export function updateFavCategory(id: number, payload: { name?: string; sort?: number }) {
  return apiSend<FavCategory>(`/api/fav-categories/${id}`, 'PATCH', payload)
}

export function deleteFavCategory(id: number) {
  return apiSend<{ ok: boolean }>(`/api/fav-categories/${id}`, 'DELETE')
}

export function listFavTags() {
  return apiGet<{ list: FavTag[] }>('/api/fav-tags')
}

export function createFavTag(name: string) {
  return apiSend<FavTag>('/api/fav-tags', 'POST', { name })
}

export function updateFavTag(id: number, name: string) {
  return apiSend<FavTag>(`/api/fav-tags/${id}`, 'PATCH', { name })
}

export function deleteFavTag(id: number) {
  return apiSend<{ ok: boolean }>(`/api/fav-tags/${id}`, 'DELETE')
}
