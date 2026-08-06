import { apiSend } from './client'

export function runJSON(raw: string, mode: string) {
  return apiSend<{ result: string; valid?: boolean }>('/api/tools/json', 'POST', { raw, mode })
}

export function runTimestamp(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/timestamp', 'POST', { raw, mode })
}

export function runBase64(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/base64', 'POST', { raw, mode })
}

export function runUUID() {
  return apiSend<{ result: string }>('/api/tools/uuid', 'POST', {})
}

export function testDB() {
  return apiSend<{ ok: boolean }>('/api/settings/test-db', 'POST', {})
}
