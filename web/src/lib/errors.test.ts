import { describe, expect, it } from 'vitest'
import { parseErrorBody } from './errors'

describe('parseErrorBody', () => {
  it('parses the API error envelope', () => {
    expect(parseErrorBody('{"error":{"code":"validation_error","message":"name is required"}}')).toEqual({
      code: 'validation_error',
      message: 'name is required',
    })
  })

  it('falls back for empty bodies', () => {
    const parsed = parseErrorBody('')
    expect(parsed.code).toBe('unknown_error')
    expect(parsed.message).toBeTruthy()
  })

  it('falls back for non-JSON bodies (e.g. a proxy error page)', () => {
    const parsed = parseErrorBody('<html>502 Bad Gateway</html>')
    expect(parsed.code).toBe('unknown_error')
  })

  it('falls back for JSON without an error field', () => {
    const parsed = parseErrorBody('{"ok":true}')
    expect(parsed.code).toBe('unknown_error')
  })

  it('keeps a missing code generic', () => {
    expect(parseErrorBody('{"error":{"message":"boom"}}')).toEqual({
      code: 'unknown_error',
      message: 'boom',
    })
  })
})
