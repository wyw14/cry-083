const API_BASE = '/api/v1'

export class APIError extends Error {
  constructor(public code: string, message: string, public requestId: string, public fields: Record<string, string>) {
    super(message)
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = sessionStorage.getItem('access_token')
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}), ...init.headers },
  })
  const body = await response.json()
  if (!response.ok) {
    const error = body.error ?? {}
    throw new APIError(error.code ?? 'REQUEST_FAILED', error.message ?? '请求失败', error.request_id ?? '', error.fields ?? {})
  }
  return body as T
}
