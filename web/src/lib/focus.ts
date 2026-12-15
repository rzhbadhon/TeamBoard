/**
 * Pure focus helpers behind the accessible drawer and modal. They live here
 * (not inside the components) so they can be unit-tested without a DOM.
 */

/** Everything that can receive keyboard focus inside a container. */
export const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

/** What a key press inside a dialog should do. */
export type DialogKeyAction = 'close' | 'trap' | 'ignore'

export function dialogKeyAction(key: string): DialogKeyAction {
  if (key === 'Escape') return 'close'
  if (key === 'Tab') return 'trap'
  return 'ignore'
}

/**
 * Index that should receive focus when Tab (or Shift+Tab) wraps inside a
 * dialog with `count` focusable elements. Returns -1 when there is nothing to
 * focus, which tells the caller to keep focus on the dialog itself.
 */
export function nextFocusIndex(count: number, current: number, shift: boolean): number {
  if (count <= 0) return -1
  if (current < 0) return shift ? count - 1 : 0
  if (shift) return current === 0 ? count - 1 : current - 1
  return current === count - 1 ? 0 : current + 1
}

/** Reads the focusable elements of a container in DOM order. */
export function focusableElements(root: Element | null | undefined): HTMLElement[] {
  if (!root) return []
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
    (element) =>
      !element.hasAttribute('disabled') &&
      !element.hasAttribute('hidden') &&
      element.getAttribute('aria-hidden') !== 'true',
  )
}
