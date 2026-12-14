import { describe, expect, it } from 'vitest'
import type { Role } from '../api/types'
import { roleHome } from './roles'

describe('roleHome', () => {
  it('sends members to My week', () => {
    expect(roleHome('member')).toBe('/week')
  })

  it('sends leads to the team board', () => {
    expect(roleHome('lead')).toBe('/board')
  })

  it('sends viewers and admins to the overview', () => {
    const expected: Record<string, string> = {
      viewer: '/overview',
      admin: '/overview',
    }
    for (const [role, path] of Object.entries(expected)) {
      expect(roleHome(role as Role)).toBe(path)
    }
  })
})
