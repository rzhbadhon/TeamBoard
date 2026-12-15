import type { ReactNode } from 'react'

import { Icon } from '../Icon'
import { Button } from './Button'

export type StatTone = 'green' | 'blue' | 'amber' | 'red'

interface StatCardProps {
  label: string
  value: number
  tone: StatTone
  icon: ReactNode
  info?: string
  /** Small trend pill, e.g. "+3 this week". */
  trend?: string
  /** One muted explanation line under the visual. */
  footer: string
  visual: ReactNode
  onDetails: () => void
  detailsLabel: string
}

/**
 * One overview number: label, pill button, big number with a coloured icon
 * chip, a trend pill, a mini visual and a muted explanation line.
 */
export function StatCard({
  label,
  value,
  tone,
  icon,
  info,
  trend,
  footer,
  visual,
  onDetails,
  detailsLabel,
}: StatCardProps) {
  return (
    <section className={`stat-card stat-card-${tone}`}>
      <header className="stat-card-header">
        <span className="stat-card-label">
          {label}
          {info ? (
            <span className="info-dot" title={info} role="img" aria-label={info}>
              i
            </span>
          ) : null}
        </span>
        <Button size="sm" variant="secondary" onClick={onDetails} className="stat-card-link" aria-label={detailsLabel}>
          <span className="stat-card-link-text">{detailsLabel}</span>
          <span className="stat-card-link-icon">
            <Icon name="chevron-right" size={14} />
          </span>
        </Button>
      </header>

      <div className="stat-card-body">
        <span className={`icon-chip icon-chip-${tone}`} aria-hidden="true">
          {icon}
        </span>
        <span className="stat-card-value">{value}</span>
        {trend ? <span className={`trend-pill trend-pill-${tone}`}>{trend}</span> : null}
      </div>

      <div className="stat-card-visual">{visual}</div>
      <p className="stat-card-footer">{footer}</p>
    </section>
  )
}
