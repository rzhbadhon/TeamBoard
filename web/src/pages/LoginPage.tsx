import { useState } from 'react'
import type { FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { strings } from '../i18n/strings'
import { roleHome } from '../lib/roles'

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
      <div className="auth-brand">
        <span className="brand-mark brand-mark-large" aria-hidden="true">
          {strings.app.short}
        </span>
        <h1>{meta?.app_name ?? strings.app.name}</h1>
        <p>{strings.app.tagline}</p>
      </div>

      <div className="auth-card card">
        <h2>{strings.login.title}</h2>
        <p className="muted">{strings.login.subtitle}</p>
        <form onSubmit={onSubmit} noValidate>
          <div className="field">
            <label htmlFor="username">{strings.login.username}</label>
            <input
              id="username"
              name="username"
              autoComplete="username"
              autoFocus
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>
          <div className="field">
            <label htmlFor="password">{strings.login.password}</label>
            <input
              id="password"
              name="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
          {error ? (
            <p className="form-error" role="alert">
              {error}
            </p>
          ) : null}
          <button type="submit" className="button button-primary button-block" disabled={submitting}>
            {submitting ? strings.login.submitting : strings.login.submit}
          </button>
        </form>
        <p className="auth-footer muted">{strings.login.footer}</p>
      </div>
    </div>
  )
}
