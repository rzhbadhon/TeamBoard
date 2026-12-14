import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { NotificationItem, NotificationsView } from '../api/types'
import { useAuth } from '../auth/context'
import { useVisiblePolling } from '../hooks/useVisiblePolling'
import { strings } from '../i18n/strings'
import { formatDateTime } from '../lib/tasks'

const POLL_INTERVAL_MS = 30_000

/** Bell with unread badge; polls every 30 s while the tab is visible. */
export function NotificationsBell() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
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

  if (!user) return null

  const openNotification = async (notification: NotificationItem) => {
    try {
      if (!notification.read) {
        await apiRequest<void>(`/notifications/${notification.id}/read`, { method: 'POST' })
      }
      setOpen(false)
      await load()
      if (notification.link) navigate(notification.link)
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    }
  }

  const markAll = async () => {
    try {
      await apiRequest<void>('/notifications/read-all', { method: 'POST' })
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    }
  }

  return (
    <div className="notifications">
      <button
        type="button"
        className="notifications-button"
        aria-expanded={open}
        aria-label={strings.notifications.open}
        onClick={() => setOpen((current) => !current)}
      >
        <svg
          width="18"
          height="18"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
        >
          <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
          <path d="M13.73 21a2 2 0 0 1-3.46 0" />
        </svg>
        {view.unread_count > 0 ? (
          <span className="notifications-badge">{view.unread_count > 9 ? '9+' : view.unread_count}</span>
        ) : null}
      </button>

      {open ? (
        <div className="notifications-panel card" role="dialog" aria-label={strings.notifications.title}>
          <div className="panel-header">
            <h2>{strings.notifications.title}</h2>
            {view.unread_count > 0 ? (
              <button type="button" className="link-button small" onClick={() => void markAll()}>
                {strings.notifications.markAll}
              </button>
            ) : null}
          </div>
          {error ? (
            <p className="form-error" role="alert">
              {error}
            </p>
          ) : null}
          {view.notifications.length === 0 ? (
            <p className="muted">{strings.notifications.empty}</p>
          ) : (
            <ul className="notification-list">
              {view.notifications.map((notification) => (
                <li key={notification.id}>
                  <button
                    type="button"
                    className={`notification-item${notification.read ? '' : ' notification-unread'}`}
                    onClick={() => void openNotification(notification)}
                  >
                    <span className="notification-title">{notification.title}</span>
                    {notification.body ? <span className="notification-body">{notification.body}</span> : null}
                    <span className="notification-time muted small">{formatDateTime(notification.created_at)}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      ) : null}
    </div>
  )
}
