import { useEffect, useId, useRef } from 'react'
import type { ReactNode } from 'react'

import { strings } from '../../i18n/strings'
import { dialogKeyAction, focusableElements, nextFocusIndex } from '../../lib/focus'
import { Icon } from '../Icon'

interface DrawerProps {
  title: string
  onClose: () => void
  children: ReactNode
  /** Extra control next to the close button. */
  headerExtra?: ReactNode
}

/**
 * Right-hand drawer (480px).
 *
 * Accessibility contract, covered by lib/focus.test.ts:
 * - Escape closes it and so does a click on the backdrop.
 * - Tab and Shift+Tab cycle inside the panel only.
 * - Focus moves into the panel on open and returns to the element that opened
 *   it (the task card) when it unmounts.
 */
export function Drawer({ title, onClose, children, headerExtra }: DrawerProps) {
  const panelRef = useRef<HTMLElement | null>(null)
  const openerRef = useRef<HTMLElement | null>(null)
  const titleId = useId()

  useEffect(() => {
    openerRef.current = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const panel = panelRef.current
    if (panel) {
      const first = focusableElements(panel)[0] ?? panel
      first.focus()
    }

    const onKeyDown = (event: KeyboardEvent) => {
      const action = dialogKeyAction(event.key)
      if (action === 'close') {
        event.stopPropagation()
        onClose()
        return
      }
      if (action !== 'trap' || !panel) return
      const items = focusableElements(panel)
      if (items.length === 0) {
        event.preventDefault()
        panel.focus()
        return
      }
      const index = items.indexOf(document.activeElement as HTMLElement)
      const next = nextFocusIndex(items.length, index, event.shiftKey)
      event.preventDefault()
      items[next].focus()
    }

    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      const opener = openerRef.current
      if (opener && document.body.contains(opener)) opener.focus()
    }
  }, [onClose])

  return (
    <div className="drawer-backdrop" role="presentation" onMouseDown={onClose}>
      <aside
        ref={panelRef}
        className="drawer"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        onMouseDown={(event) => event.stopPropagation()}
      >
        <header className="drawer-header">
          <span className="drawer-eyebrow">{title}</span>
          <div className="drawer-header-actions">
            {headerExtra}
            <button
              type="button"
              className="icon-button"
              onClick={onClose}
              aria-label={strings.common.close}
            >
              <Icon name="close" size={18} />
            </button>
          </div>
          <span id={titleId} className="visually-hidden">
            {title}
          </span>
        </header>
        <div className="drawer-body">{children}</div>
      </aside>
    </div>
  )
}
