import { parseErrorBody } from '../lib/errors'

let csrfToken: string | null = null

/** Keeps the CSRF token used for all state-changing requests. */
export function setCsrfToken(token: string | null): void {
  csrfToken = token
}

/** Returns the current CSRF token for non-JSON requests (uploads). */
export function getCsrfToken(): string | null {
  return csrfToken
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

/** Thin JSON fetch wrapper for the versioned API under /api/v1. */
export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  const method = (init.method ?? 'GET').toUpperCase()
  if (init.body !== undefined) headers.set('Content-Type', 'application/json')
  if (csrfToken && method !== 'GET' && method !== 'HEAD') {
    headers.set('X-CSRF-Token', csrfToken)
  }

  const response = await fetch(`/api/v1${path}`, { ...init, headers })
  if (response.status === 204) return undefined as T

  const text = await response.text()
  if (!response.ok) {
    const parsed = parseErrorBody(text)
    throw new ApiError(response.status, parsed.code, parsed.message)
  }
  return (text ? JSON.parse(text) : undefined) as T
}
