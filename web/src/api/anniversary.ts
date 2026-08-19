import { apiGet, apiSend } from './client'

export type Anniversary = {
  id: number
  title: string
  eventOn: string
  cycle: string
  remindDays: number
  note: string
  createdAt?: string
  updatedAt?: string
}

export type AnniversarySoonItem = {
  anniversary: Anniversary
  nextOn: string
  daysLeft: number
}

export function listAnniversaries() {
  return apiGet<{ list: Anniversary[] }>('/api/anniversaries')
}

export function listAnniversariesSoon(within = 30) {
  return apiGet<{ list: AnniversarySoonItem[] }>(
    `/api/anniversaries?soon=1&within=${within}`,
  )
}

export function createAnniversary(payload: {
  title: string
  eventOn: string
  cycle?: string
  remindDays?: number
  note?: string
}) {
  return apiSend<Anniversary>('/api/anniversaries', 'POST', payload)
}

export function updateAnniversary(
  id: number,
  payload: Partial<{
    title: string
    eventOn: string
    cycle: string
    remindDays: number
    note: string
  }>,
) {
  return apiSend<Anniversary>(`/api/anniversaries/${id}`, 'PATCH', payload)
}

export function deleteAnniversary(id: number) {
  return apiSend<{ ok: boolean }>(`/api/anniversaries/${id}`, 'DELETE')
}
