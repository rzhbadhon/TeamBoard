import type { Role } from '../api/types'

/** The home page each role lands on after login. */
export function roleHome(role: Role): string {
  switch (role) {
    case 'member':
      return '/week'
    case 'lead':
      return '/board'
    case 'viewer':
    case 'admin':
      return '/overview'
  }
}
