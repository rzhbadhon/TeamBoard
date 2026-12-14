import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'
import { roleHome } from '../lib/roles'

export function ChangePasswordPage() {
  const { user, changePassword } = useAuth()
  const navigate = useNavigate()
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [done, setDone] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const forced = user?.must_change_password ?? false

  const onSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (next !== confirm) {
      setError(strings.changePassword.mismatch)
      return
    }
    setSubmitting(true)
    setError(null)
    try {
      await changePassword(current, next)
      if (forced && user) {
        navigate(roleHome(user.role), { replace: true })
      } else {
        setDone(true)
        setCurrent('')
        setNext('')
        setConfirm('')
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="page page-narrow">
      <PageHeader title={strings.changePassword.title} />
      {forced ? <p className="notice notice-info">{strings.changePassword.forced}</p> : null}
      {done ? <p className="notice notice-success">{strings.changePassword.done}</p> : null}

      <form className="card form-card" onSubmit={onSubmit} noValidate>
        <div className="field">
          <label htmlFor="current">{strings.changePassword.current}</label>
          <input
            id="current"
            type="password"
            autoComplete="current-password"
            value={current}
            onChange={(e) => setCurrent(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor="next">{strings.changePassword.next}</label>
          <input
            id="next"
            type="password"
            autoComplete="new-password"
            value={next}
            onChange={(e) => setNext(e.target.value)}
          />
          <span className="field-hint">{strings.changePassword.hint}</span>
        </div>
        <div className="field">
          <label htmlFor="confirm">{strings.changePassword.confirm}</label>
          <input
            id="confirm"
            type="password"
            autoComplete="new-password"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
          />
        </div>
        {error ? (
          <p className="form-error" role="alert">
            {error}
          </p>
        ) : null}
        <button type="submit" className="button button-primary" disabled={submitting}>
          {submitting ? strings.changePassword.submitting : strings.changePassword.submit}
        </button>
      </form>
    </div>
  )
}
