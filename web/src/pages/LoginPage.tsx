import { useState } from 'react'
import type { FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { Icon } from '../components/Icon'
import { Button } from '../components/ui/Button'
import { strings } from '../i18n/strings'
import { roleHome } from '../lib/roles'

/** Single centred card on the page background: logo, title, fields, action. */
export function LoginPage() {
  const { user, login, meta } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  if (user) {
    return <Navigate to={user.must_change_password ? '/change-password' : roleHome(user.role)} replace />
  }

  const onSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!username.trim() || !password) {
      setError(strings.login.missingFields)
      return
    }
    setSubmitting(true)
    setError(null)
    try {
      const loggedIn = await login(username.trim(), password)
      const from = (location.state as { from?: string } | null)?.from
      if (loggedIn.must_change_password) {
        navigate('/change-password', { replace: true })
      } else if (from && from !== '/login') {
        navigate(from, { replace: true })
      } else {
        navigate(roleHome(loggedIn.role), { replace: true })
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="auth-logo">
          <span className="brand-mark" aria-hidden="true">
            <Icon name="kanban" size={18} />
          </span>
          <span className="brand-name">{meta?.app_name ?? strings.app.name}</span>
        </div>

        <div>
          <h1 className="auth-title">{strings.login.title}</h1>
          <p className="auth-subtitle">{strings.login.subtitle}</p>
        </div>

        <form className="auth-form" onSubmit={onSubmit} noValidate>
          <div className="field">
            <label htmlFor="login-username">{strings.login.username}</label>
            <input
              id="login-username"
              name="username"
              autoComplete="username"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
            />
          </div>
          <div className="field">
            <label htmlFor="login-password">{strings.login.password}</label>
            <input
              id="login-password"
              name="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </div>

          {error ? (
            <p className="error-line" role="alert">
              {error}
            </p>
          ) : null}

          <Button type="submit" variant="primary" className="auth-submit" disabled={submitting}>
            {submitting ? strings.login.submitting : strings.login.submit}
          </Button>
        </form>

        <p className="auth-footer">{strings.login.footer}</p>
      </div>
    </div>
  )
}
