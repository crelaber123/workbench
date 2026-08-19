import { apiGet, apiSend } from './client'
import type { ListResult } from './memo'

export type LedgerCategory = {
  id: number
  kind: string
  name: string
  sort: number
}

export type LedgerEntry = {
  id: number
  kind: string
  amount: number
  categoryId: number
  occurredOn: string
  note: string
  category?: LedgerCategory
}

export type LedgerSummary = {
  month: string
  income: number
  expense: number
  balance: number
  byCategory: { categoryId: number; kind: string; name: string; total: number }[]
}

export type LedgerMonthBrief = {
  month: string
  income: number
  expense: number
}

export function listLedgerCategories(kind?: string) {
  const q = kind ? `?kind=${encodeURIComponent(kind)}` : ''
  return apiGet<{ list: LedgerCategory[] }>(`/api/ledger/categories${q}`)
}

export function createLedgerCategory(payload: { kind: string; name: string; sort?: number }) {
  return apiSend<LedgerCategory>('/api/ledger/categories', 'POST', payload)
}

export function updateLedgerCategory(id: number, payload: Partial<LedgerCategory>) {
  return apiSend<LedgerCategory>(`/api/ledger/categories/${id}`, 'PATCH', payload)
}

export function deleteLedgerCategory(id: number) {
  return apiSend<{ ok: boolean }>(`/api/ledger/categories/${id}`, 'DELETE')
}

export function listLedgerEntries(opts?: {
  cursor?: number
  kind?: string
  categoryId?: number
  month?: string
}) {
  const params = new URLSearchParams()
  if (opts?.cursor) params.set('cursor', String(opts.cursor))
  if (opts?.kind) params.set('kind', opts.kind)
  if (opts?.categoryId) params.set('categoryId', String(opts.categoryId))
  if (opts?.month) params.set('month', opts.month)
  const q = params.toString()
  return apiGet<ListResult<LedgerEntry>>(`/api/ledger/entries${q ? `?${q}` : ''}`)
}

export function createLedgerEntry(payload: {
  kind: string
  amount: number
  categoryId: number
  occurredOn: string
  note?: string
}) {
  return apiSend<LedgerEntry>('/api/ledger/entries', 'POST', payload)
}

export function updateLedgerEntry(
  id: number,
  payload: Partial<{
    kind: string
    amount: number
    categoryId: number
    occurredOn: string
    note: string
  }>,
) {
  return apiSend<LedgerEntry>(`/api/ledger/entries/${id}`, 'PATCH', payload)
}

export function deleteLedgerEntry(id: number) {
  return apiSend<{ ok: boolean }>(`/api/ledger/entries/${id}`, 'DELETE')
}

export function ledgerSummary(month: string) {
  return apiGet<LedgerSummary>(`/api/ledger/summary?month=${encodeURIComponent(month)}`)
}

export function formatYuan(cents: number) {
  return (cents / 100).toFixed(2)
}
