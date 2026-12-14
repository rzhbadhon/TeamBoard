import { Link } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { roleHome } from '../lib/roles'
import { strings } from '../i18n/strings'

export function NotFoundPage() {
  const { user } = useAuth()
  return (
    <div className="page">
      <div className="empty-state card">
        <h1>{strings.pages.notFound.title}</h1>
        <p className="muted">{strings.pages.notFound.subtitle}</p>
        <Link className="button button-primary" to={user ? roleHome(user.role) : '/login'}>
          {strings.pages.notFound.back}
        </Link>
      </div>
    </div>
  )
}
