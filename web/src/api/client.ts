import { clearSession, getToken } from '../lib/auth'

type ApiBody<T> = {
  code: number
  message: string
  data: T
}

function authHeaders(extra?: HeadersInit): HeadersInit {
  const token = getToken()
  const h: Record<string, string> = {}
  if (token) h.Authorization = `Bearer ${token}`
  if (extra) {
    const e = new Headers(extra)
    e.forEach((v, k) => {
      h[k] = v
    })
  }
  return h
}

async function parse<T>(res: Response): Promise<T> {
  const text = await res.text()
  let body: ApiBody<T>
  try {
    body = JSON.parse(text) as ApiBody<T>
  } catch {
    throw new Error(
      res.ok
        ? '服务器返回了无效响应'
        : `服务异常（HTTP ${res.status}），请确认 MySQL 与 API 已启动`,
    )
  }
  if (body.code === 401) {
    clearSession()
    if (!window.location.pathname.startsWith('/login')) {
      window.location.assign('/login')
    }
    throw new Error(body.message || '未授权')
  }
  if (body.code !== 0) {
    throw new Error(body.message || 'request failed')
  }
  return body.data
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(path, { headers: authHeaders() })
  return parse<T>(res)
}

export async function apiSend<T>(
  path: string,
  method: string,
  payload?: unknown,
): Promise<T> {
  const headers = authHeaders(
    payload ? { 'Content-Type': 'application/json' } : undefined,
  )
  const res = await fetch(path, {
    method,
    headers,
    body: payload ? JSON.stringify(payload) : undefined,
  })
  return parse<T>(res)
}
