import { Navigate, Outlet, useLocation } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { roleHome } from '../lib/roles'
import { strings } from '../i18n/strings'

export function FullPageLoader() {
  return (
    <div className="full-page-loader" role="status">
      <span className="spinner" aria-hidden="true" />
      {strings.common.loading}
    </div>
  )
}

/** Requires a logged-in user; otherwise sends them to the login page. */
export function RequireAuth() {
  const { user, loading } = useAuth()
  const location = useLocation()
  if (loading) return <FullPageLoader />
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />
  return <Outlet />
}

/** Forces users with a temporary password through the change-password page. */
export function RequirePasswordChanged() {
  const { user } = useAuth()
  if (user?.must_change_password) return <Navigate to="/change-password" replace />
  return <Outlet />
}

/** Admin-only area. Everyone else is sent to their home page. */
export function RequireAdmin() {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  if (user.role !== 'admin') return <Navigate to={roleHome(user.role)} replace />
  return <Outlet />
}
