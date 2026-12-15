import type { ReactNode } from 'react'

interface CardProps {
  title?: string
  /** Muted line under the title (optional). */
  subtitle?: string
  /** Small info icon with a native tooltip. */
  info?: string
  /** Pill button or extra control on the right of the header. */
  action?: ReactNode
  className?: string
  children?: ReactNode
}

/** White panel with a 20px radius and no shadow. */
export function Card({ title, subtitle, info, action, className = '', children }: CardProps) {
  return (
    <section className={`card${className ? ` ${className}` : ''}`}>
      {title || action ? (
        <header className="card-header">
          <div className="card-heading">
            <h2 className="card-title">
              {title}
              {info ? (
                <span className="info-dot" title={info} aria-label={info} role="img">
                  i
                </span>
              ) : null}
            </h2>
            {subtitle ? <p className="card-subtitle">{subtitle}</p> : null}
          </div>
          {action ? <div className="card-action">{action}</div> : null}
        </header>
      ) : null}
      {children}
    </section>
  )
}

/** Inner panel used for grouped fields and quiet sections. */
export function InnerPanel({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <div className={`inner-panel${className ? ` ${className}` : ''}`}>{children}</div>
}
