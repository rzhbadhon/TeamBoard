import { useNavigate } from 'react-router-dom'

import { strings } from '../i18n/strings'
import { useNotifications } from '../hooks/useNotifications'
import { formatDateTime } from '../lib/tasks'
import { Icon } from '../components/Icon'
import { Button } from '../components/ui/Button'
import { Card } from '../components/ui/Card'
import { EmptyState, ErrorLine } from '../components/ui/EmptyState'

/** Full notification list; the mobile tab bar points here. */
export function NotificationsPage() {
  const navigate = useNavigate()
  const { view, error, markRead, markAll } = useNotifications()

  return (
    <div className="notifications-page">
      <header className="page-header">
        <div>
          <h1 className="page-title">{strings.notifications.title}</h1>
        </div>
        {view.unread_count > 0 ? (
          <div className="page-actions">
            <Button variant="secondary" onClick={() => void markAll()}>
              {strings.notifications.markAll}
            </Button>
          </div>
        ) : null}
      </header>

      <Card>
        {error ? <ErrorLine message={error} /> : null}
        {view.notifications.length === 0 && !error ? (
          <EmptyState
            icon={<Icon name="bell" size={22} />}
            tone="blue"
            message={strings.notifications.empty}
            actionLabel={strings.sidebar.openBoard}
            onAction={() => navigate('/board')}
          />
        ) : null}
        {view.notifications.length > 0 ? (
          <ul className="notification-list">
            {view.notifications.map((notification) => (
              <li key={notification.id}>
                <button
                  type="button"
                  className={`notification-item${notification.read ? '' : ' notification-unread'}`}
                  onClick={() => {
                    void markRead(notification).then(() => {
                      if (notification.link) navigate(notification.link)
                    })
                  }}
                >
                  <span className="notification-title">{notification.title}</span>
                  {notification.body ? <span className="notification-body">{notification.body}</span> : null}
                  <span className="notification-time">{formatDateTime(notification.created_at)}</span>
                </button>
              </li>
            ))}
          </ul>
        ) : null}
      </Card>
    </div>
  )
}
