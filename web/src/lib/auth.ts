const TOKEN_KEY = 'workbench.token'
const USER_KEY = 'workbench.user'

export type AuthUser = {
  id: number
  username: string
  role: string
  status: number
}

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function getAuthUser(): AuthUser | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    if (!raw) return null
    return JSON.parse(raw) as AuthUser
  } catch {
    return null
  }
}

export function setSession(token: string, user: AuthUser) {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USER_KEY, JSON.stringify(user))
  window.dispatchEvent(new CustomEvent('workbench:auth'))
}

export function clearSession() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
  window.dispatchEvent(new CustomEvent('workbench:auth'))
}

export function isAdmin(): boolean {
  return getAuthUser()?.role === 'admin'
}
