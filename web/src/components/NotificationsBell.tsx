import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { strings } from '../i18n/strings'
import { useNotifications } from '../hooks/useNotifications'
import { formatDateTime } from '../lib/tasks'
import { Icon } from './Icon'

/** Round bell button in the top bar with an unread badge and a small panel. */
export function NotificationsBell() {
  const [open, setOpen] = useState(false)
  const navigate = useNavigate()
  const { view, error, markRead, markAll } = useNotifications()
  const wrapRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const onDocMouseDown = (event: MouseEvent) => {
      if (!wrapRef.current?.contains(event.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onDocMouseDown)
    return () => document.removeEventListener('mousedown', onDocMouseDown)
  }, [])

  const openNotification = async (index: number) => {
    const notification = view.notifications[index]
    try {
      await markRead(notification)
      setOpen(false)
      if (notification.link) navigate(notification.link)
    } catch {
      // The panel keeps working; polling retries on the next tick.
    }
  }

  return (
    <div className="notifications" ref={wrapRef}>
      <button
        type="button"
        className="bell-button"
        aria-label={strings.notifications.open}
        aria-expanded={open}
        onClick={() => setOpen((current) => !current)}
      >
        <Icon name="bell" size={18} />
        {view.unread_count > 0 ? (
          <span className="bell-badge">{view.unread_count > 9 ? '9+' : view.unread_count}</span>
        ) : null}
      </button>

      {open ? (
        <div className="notifications-panel card" role="dialog" aria-label={strings.notifications.title}>
          <div className="panel-header">
            <h2 className="card-title">{strings.notifications.title}</h2>
            {view.unread_count > 0 ? (
              <button type="button" className="link-button small" onClick={() => void markAll()}>
                {strings.notifications.markAll}
              </button>
            ) : null}
          </div>
          {error ? <p className="error-line">{error}</p> : null}
          {view.notifications.length === 0 ? (
            <p className="muted">{strings.notifications.empty}</p>
          ) : (
            <ul className="notification-list">
              {view.notifications.map((notification, index) => (
                <li key={notification.id}>
                  <button
                    type="button"
                    className={`notification-item${notification.read ? '' : ' notification-unread'}`}
                    onClick={() => void openNotification(index)}
                  >
                    <span className="notification-title">{notification.title}</span>
                    {notification.body ? <span className="notification-body">{notification.body}</span> : null}
                    <span className="notification-time">{formatDateTime(notification.created_at)}</span>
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
