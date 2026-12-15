import { describe, expect, it } from 'vitest'

import { dialogKeyAction, nextFocusIndex } from './focus'

describe('dialog keyboard contract', () => {
  it('closes on Escape only', () => {
    expect(dialogKeyAction('Escape')).toBe('close')
    expect(dialogKeyAction('Enter')).toBe('ignore')
    expect(dialogKeyAction('Tab')).toBe('trap')
  })

  it('wraps Tab forward and backward inside the drawer', () => {
    // Three focusable controls: indexes 0, 1, 2.
    expect(nextFocusIndex(3, 0, false)).toBe(1)
    expect(nextFocusIndex(3, 1, false)).toBe(2)
    expect(nextFocusIndex(3, 2, false)).toBe(0)
    expect(nextFocusIndex(3, 0, true)).toBe(2)
    expect(nextFocusIndex(3, 2, true)).toBe(1)
  })

  it('sends focus to an edge when nothing inside is focused yet', () => {
    expect(nextFocusIndex(4, -1, false)).toBe(0)
    expect(nextFocusIndex(4, -1, true)).toBe(3)
  })

  it('reports no target when the dialog has no focusable element', () => {
    expect(nextFocusIndex(0, -1, false)).toBe(-1)
    expect(nextFocusIndex(0, 0, true)).toBe(-1)
  })
})
