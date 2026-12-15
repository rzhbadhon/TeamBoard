import type { ReactNode } from 'react'

import { Avatar } from './Avatar'

interface ListRowProps {
  name: string
  title: string
  meta: string
  trailing?: ReactNode
  onClick?: () => void
  leading?: ReactNode
}

/** Avatar + two lines of text + a status chip, with a divider between rows. */
export function ListRow({ name, title, meta, trailing, onClick, leading }: ListRowProps) {
  const content = (
    <>
      {leading ?? <Avatar name={name} size={32} />}
      <span className="list-row-text">
        <span className="list-row-title">{title}</span>
        <span className="list-row-meta">{meta}</span>
      </span>
      {trailing ? <span className="list-row-trailing">{trailing}</span> : null}
    </>
  )

  if (onClick) {
    return (
      <button type="button" className="list-row list-row-button" onClick={onClick}>
        {content}
      </button>
    )
  }
  return <div className="list-row">{content}</div>
}

/** Rows container that draws the dividers between children. */
export function List({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <div className={`list${className ? ` ${className}` : ''}`}>{children}</div>
}
