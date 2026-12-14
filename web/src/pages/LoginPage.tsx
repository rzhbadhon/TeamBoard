import { useState } from 'react'
import type { FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { Icon } from '../components/Icon'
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

  const appName = meta?.app_name ?? strings.app.name
  const highlights = [
    strings.login.highlights.plan,
    strings.login.highlights.progress,
    strings.login.highlights.selfHosted,
  ]

  return (
    <div className="auth-page">
      <div className="auth-shell">
        <aside className="auth-aside">
          <div className="auth-aside-top">
            <div className="brand">
              <div className="brand-mark" aria-hidden="true">
                <Icon name="kanban" size={19} />
              </div>
              <span className="brand-name">{appName}</span>
            </div>
          </div>

          <div className="auth-aside-copy">
            <p className="auth-headline">{strings.login.headline}</p>
            <p>{strings.login.aside}</p>
          </div>

          <ul className="auth-highlights">
            {highlights.map((highlight) => (
              <li key={highlight.title}>
                <Icon name="check-circle" size={17} className="auth-highlight-icon" />
                <div>
                  <span>{highlight.title}</span>
                  <p>{highlight.body}</p>
                </div>
              </li>
            ))}
          </ul>
        </aside>

        <main className="auth-main">
          <div className="auth-mobile-brand">
            <div className="brand-mark" aria-hidden="true">
              <Icon name="kanban" size={17} />
            </div>
            <span className="brand-name">{appName}</span>
          </div>

          <div className="auth-card">
            <header className="auth-card-header">
              <h1>{strings.login.title}</h1>
              <p>{strings.login.subtitle}</p>
            </header>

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

            <p className="auth-footer">{strings.login.footer}</p>
          </div>
        </main>
      </div>
    </div>
  )
}
