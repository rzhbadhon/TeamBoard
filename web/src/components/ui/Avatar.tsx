import { initials, avatarTone } from '../../lib/avatar'
import type { ReactNode } from 'react'

interface AvatarProps {
  name: string
  size?: 24 | 32 | 40
  title?: string
}

/** Initials in a soft coloured circle. */
export function Avatar({ name, size = 32, title }: AvatarProps) {
  const tone = avatarTone(name)
  return (
    <span
      className={`avatar avatar-${size} avatar-tone-${tone}`}
      title={title ?? name}
      aria-hidden="true"
    >
      {initials(name)}
    </span>
  )
}

/** Overlapping avatars used as a person filter. */
export function AvatarStack({ names, max = 4 }: { names: string[]; max?: number }): ReactNode {
  const shown = names.slice(0, max)
  const rest = names.length - shown.length
  return (
    <span className="avatar-stack">
      {shown.map((name) => (
        <Avatar key={name} name={name} size={24} />
      ))}
      {rest > 0 ? <span className="avatar avatar-24 avatar-tone-more">+{rest}</span> : null}
    </span>
  )
}
