export interface ParsedError {
  code: string
  message: string
}

const fallback: ParsedError = {
  code: 'unknown_error',
  message: 'Something went wrong. Please try again.',
}

/**
 * Parses the API error envelope {"error":{"code":"...","message":"..."}}.
 * Returns a friendly fallback for non-JSON or malformed bodies.
 */
export function parseErrorBody(body: string): ParsedError {
  if (!body) return fallback
  try {
    const data = JSON.parse(body) as { error?: { code?: string; message?: string } }
    if (data && typeof data === 'object' && data.error && data.error.message) {
      return {
        code: data.error.code ?? 'unknown_error',
        message: data.error.message,
      }
    }
  } catch {
    // Not JSON: fall through.
  }
  return fallback
}
