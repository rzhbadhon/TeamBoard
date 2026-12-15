import type { ReactNode } from 'react'

import { strings } from '../../i18n/strings'
import { Button } from './Button'

/** Soft circular icon, one line and one action. */
export function EmptyState({
  icon,
  message,
  actionLabel,
  onAction,
  tone = 'green',
}: {
  icon: ReactNode
  message: string
  actionLabel?: string
  onAction?: () => void
  tone?: 'green' | 'blue' | 'grey'
}) {
  return (
    <div className="empty-state">
      <span className={`empty-state-icon empty-state-icon-${tone}`} aria-hidden="true">
        {icon}
      </span>
      <p>{message}</p>
      {actionLabel && onAction ? (
        <Button variant="primary" size="sm" onClick={onAction}>
          {actionLabel}
        </Button>
      ) : null}
    </div>
  )
}

/** Loading and error lines shared by every screen. */
export function LoadingLine({ text = strings.common.loading }: { text?: string }) {
  return (
    <p className="loading-line" role="status">
      <span className="loading-dot" aria-hidden="true" />
      {text}
    </p>
  )
}

export function ErrorLine({ message }: { message: string }) {
  return (
    <p className="error-line" role="alert">
      {message}
    </p>
  )
}
