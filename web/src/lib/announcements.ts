import type { AnnouncementAudience, Role } from '../api/types'

/**
 * Audiences a role may post to (mirror of the server policy):
 * admin anywhere, lead only their team, viewer only leads/everyone.
 */
export function postableAudiences(role: Role): AnnouncementAudience[] {
  switch (role) {
    case 'admin':
      return ['team', 'leads', 'everyone']
    case 'lead':
      return ['team']
    case 'viewer':
      return ['leads', 'everyone']
    default:
      return []
  }
}
