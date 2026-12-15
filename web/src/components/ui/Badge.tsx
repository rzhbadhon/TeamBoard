import type { ReactNode } from 'react'

import { strings } from '../../i18n/strings'

export type BadgeTone = 'grey' | 'blue' | 'amber' | 'violet' | 'green' | 'red' | 'accent'

/** Soft background + strong text, pill shape. Never colour alone: the label
 * always spells out the status. */
export function Badge({
  tone = 'grey',
  children,
  dot = false,
}: {
  tone?: BadgeTone
  children: ReactNode
  dot?: boolean
}) {
  return (
    <span className={`badge badge-tone-${tone}`}>
      {dot ? <span className="badge-dot" aria-hidden="true" /> : null}
      {children}
    </span>
  )
}

const statusTones: Record<string, BadgeTone> = {
  todo: 'grey',
  doing: 'blue',
  blocked: 'amber',
  review: 'violet',
  done: 'green',
}

/** Status label with its fixed colour from the design system. */
export function StatusChip({ status, overdue = false }: { status: string; overdue?: boolean }) {
  if (overdue && status !== 'done') {
    return (
      <span className="badge badge-tone-red">
        <span className="badge-dot" aria-hidden="true" />
        {strings.statuses[status as keyof typeof strings.statuses] ?? status}
      </span>
    )
  }
  const tone = statusTones[status] ?? 'grey'
  return (
    <span className={`badge badge-tone-${tone}`}>
      <span className="badge-dot" aria-hidden="true" />
      {strings.statuses[status as keyof typeof strings.statuses] ?? status}
    </span>
  )
}

const priorityTones: Record<string, BadgeTone> = {
  low: 'grey',
  normal: 'blue',
  high: 'amber',
}

/** Priority as a small chip. */
export function PriorityChip({ priority }: { priority: string }) {
  return (
    <span className={`badge badge-small badge-tone-${priorityTones[priority] ?? 'grey'}`}>
      {strings.priorities[priority as keyof typeof strings.priorities] ?? priority}
    </span>
  )
}
