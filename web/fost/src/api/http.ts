export class HTTPError extends Error {
  status: number
  statusText: string

  constructor(status: number, statusText: string, message?: string) {
    super(message || statusText)
    this.name = 'HTTPError'
    this.status = status
    this.statusText = statusText
  }
}

function parseErrorMessage(rawText: string, status: number): string {
  const fallback = `HTTP ${status}`
  const trimmed = rawText.trim()
  if (!trimmed) {
    return fallback
  }
  try {
    const parsed = JSON.parse(trimmed)
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      const record = parsed as Record<string, unknown>
      const msg = record.Msg || record.msg
      if (typeof msg === 'string' && msg.trim()) {
        return msg.trim()
      }
    }
    return fallback
  } catch {
    return trimmed.startsWith('<') ? fallback : trimmed.slice(0, 200)
  }
}

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(url, {
    credentials: 'include',
    ...options,
  })
  if (!response.ok) {
    const rawText = await response.text().catch(() => '')
    throw new HTTPError(
      response.status,
      response.statusText,
      parseErrorMessage(rawText, response.status),
    )
  }
  if (response.status === 204) {
    return {} as T
  }
  const contentType = response.headers.get('content-type')
  if (contentType && contentType.includes('application/json')) {
    return response.json()
  }
  return response.text() as unknown as T
}

export const http = {
  get: <T>(url: string, options?: RequestInit) =>
    request<T>(url, { ...options, method: 'GET' }),
}
