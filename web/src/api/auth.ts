import { apiGet, apiSend } from './client'
import type { AuthUser } from '../lib/auth'

export type LoginResult = {
  token: string
  user: AuthUser
}

export function login(username: string, password: string) {
  return apiSend<LoginResult>('/api/auth/login', 'POST', { username, password })
}

export function fetchMe() {
  return apiGet<AuthUser>('/api/auth/me')
}

export function changePassword(oldPassword: string, newPassword: string) {
  return apiSend<{ ok: boolean }>('/api/auth/password', 'POST', { oldPassword, newPassword })
}

export function listUsers() {
  return apiGet<{ list: AuthUser[] }>('/api/users')
}

export function createUser(username: string, password: string, role: string) {
  return apiSend<AuthUser>('/api/users', 'POST', { username, password, role })
}

export function setUserStatus(id: number, status: number) {
  return apiSend<{ ok: boolean }>(`/api/users/${id}/status`, 'PATCH', { status })
}

export function resetUserPassword(id: number, password: string) {
  return apiSend<{ ok: boolean }>(`/api/users/${id}/password`, 'POST', { password })
}
