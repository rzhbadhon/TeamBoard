import { useEffect, useRef } from 'react'

/**
 * Calls callback every intervalMs, but only while the tab is visible.
 * Used for the 30 s notification poll.
 */
export function useVisiblePolling(callback: () => void, intervalMs: number): void {
  const saved = useRef(callback)

  useEffect(() => {
    saved.current = callback
  }, [callback])

  useEffect(() => {
    const tick = () => {
      if (document.visibilityState === 'visible') saved.current()
    }
    const timer = window.setInterval(tick, intervalMs)
    document.addEventListener('visibilitychange', tick)
    return () => {
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', tick)
    }
  }, [intervalMs])
}
