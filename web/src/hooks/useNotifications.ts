import { useCallback, useEffect, useState } from 'react'

import { apiRequest } from '../api/client'
import type { NotificationItem, NotificationsView } from '../api/types'
import { strings } from '../i18n/strings'
import { useVisiblePolling } from './useVisiblePolling'

const POLL_INTERVAL_MS = 30_000

/** Loads the notification list and unread badge, polling every 30 s while the
 * tab is visible (paused when hidden). */
export function useNotifications() {
  const [view, setView] = useState<NotificationsView>({ notifications: [], unread_count: 0 })
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      setView(await apiRequest<NotificationsView>('/notifications'))
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  useVisiblePolling(() => {
    void load()
  }, POLL_INTERVAL_MS)

  const markRead = useCallback(
    async (notification: NotificationItem) => {
      if (notification.read) return
      await apiRequest<void>(`/notifications/${notification.id}/read`, { method: 'POST' })
      await load()
    },
    [load],
  )

  const markAll = useCallback(async () => {
    await apiRequest<void>('/notifications/read-all', { method: 'POST' })
    await load()
  }, [load])

  return { view, error, markRead, markAll, reload: load }
}
