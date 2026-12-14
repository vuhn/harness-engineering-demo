import { clearToken, getToken } from './session'

/** A failed call. status is 0 when the gateway could not be reached. */
export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

const unreachable = 'Cannot reach the server. Check your connection and try again.'
const unavailable = 'The server is unavailable. Try again in a moment.'

/** Calls the gateway, with the token when one is kept. */
export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const token = getToken()
  const headers: Record<string, string> = {}
  if (token) headers.Authorization = `Bearer ${token}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  let response: Response
  try {
    response = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) })
  } catch {
    throw new ApiError(0, unreachable)
  }
  // An error page from a proxy is not JSON.
  const answer: unknown = await response.json().catch(() => null)
  if (response.ok) {
    if (answer === null) throw new ApiError(response.status, unavailable)
    return answer as T
  }
  // The token was refused: drop it, unless a newer sign-in has replaced it.
  if (response.status === 401 && token && getToken() === token) clearToken()
  const message = (answer as { message?: unknown } | null)?.message
  throw new ApiError(
    response.status,
    response.status < 500 && typeof message === 'string' && message ? message : unavailable,
  )
}
