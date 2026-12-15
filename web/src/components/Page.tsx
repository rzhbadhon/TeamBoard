import type { ReactNode } from 'react'

/** Standard page heading used on every page. */
export function PageHeader({
  title,
  subtitle,
  actions,
}: {
  title: string
  subtitle?: string
  actions?: ReactNode
}) {
  return (
    <header className="page-header">
      <div>
        <h1 className="page-title">{title}</h1>
        {subtitle ? <p className="page-subtitle">{subtitle}</p> : null}
      </div>
      {actions ? <div className="page-actions">{actions}</div> : null}
    </header>
  )
}

/** Honest placeholder for screens that belong to a later phase. */
export function ComingSoon({ title, description, phase }: { title: string; description: string; phase: string }) {
  return (
    <section className="card coming-soon padded">
      <span className="badge badge-brand">{phase}</span>
      <h2>{title}</h2>
      <p>{description}</p>
    </section>
  )
}
