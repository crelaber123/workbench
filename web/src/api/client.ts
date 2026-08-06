type ApiBody<T> = {
  code: number
  message: string
  data: T
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(path)
  const body = (await res.json()) as ApiBody<T>
  if (body.code !== 0) {
    throw new Error(body.message || 'request failed')
  }
  return body.data
}

export async function apiSend<T>(
  path: string,
  method: string,
  payload?: unknown,
): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: payload ? { 'Content-Type': 'application/json' } : undefined,
    body: payload ? JSON.stringify(payload) : undefined,
  })
  const body = (await res.json()) as ApiBody<T>
  if (body.code !== 0) {
    throw new Error(body.message || 'request failed')
  }
  return body.data
}
