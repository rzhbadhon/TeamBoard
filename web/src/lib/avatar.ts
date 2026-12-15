/** One deterministic soft colour per person, picked from the name. */
const avatarTones = ['accent', 'blue', 'amber', 'violet'] as const

export type AvatarTone = (typeof avatarTones)[number]

/** Stable hash so a person keeps the same colour everywhere. */
export function avatarTone(name: string): AvatarTone {
  let hash = 0
  for (let i = 0; i < name.length; i += 1) {
    hash = (hash * 31 + name.charCodeAt(i)) % 100000
  }
  return avatarTones[hash % avatarTones.length]
}

/** First two letters of a display name, upper case. */
export function initials(name: string): string {
  const parts = name.split(/\s+/).filter(Boolean)
  if (parts.length === 0) return '?'
  return parts
    .map((part) => part[0])
    .slice(0, 2)
    .join('')
    .toUpperCase()
}
