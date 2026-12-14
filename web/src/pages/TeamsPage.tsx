import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { apiRequest } from '../api/client'
import type { Team, TeamResponse, TeamsResponse } from '../api/types'
import { PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

export function TeamsPage() {
  const [teams, setTeams] = useState<Team[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const [name, setName] = useState('')
  const [renaming, setRenaming] = useState<Team | null>(null)
  const [renameValue, setRenameValue] = useState('')

  const load = useCallback(async () => {
    try {
      const res = await apiRequest<TeamsResponse>('/teams')
      setTeams(res.teams)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const submitCreate = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TeamResponse>('/teams', {
        method: 'POST',
        body: JSON.stringify({ name }),
      })
      setName('')
      setNotice(strings.teams.created)
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const submitRename = async (event: FormEvent) => {
    event.preventDefault()
    if (!renaming) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TeamResponse>(`/teams/${renaming.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ name: renameValue }),
      })
      setRenaming(null)
      setRenameValue('')
      setNotice(strings.teams.renamed)
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="page">
      <PageHeader title={strings.pages.teams.title} subtitle={strings.pages.teams.subtitle} />

      {notice ? (
        <p className="notice notice-success" role="status">
          {notice}
        </p>
      ) : null}
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      <form className="card form-card form-inline" onSubmit={submitCreate}>
        <h2>{strings.teams.createTitle}</h2>
        <div className="field">
          <label htmlFor="team-name">{strings.teams.name}</label>
          <input id="team-name" value={name} onChange={(e) => setName(e.target.value)} />
        </div>
        <button type="submit" className="button button-primary" disabled={busy || !name.trim()}>
          {busy ? strings.teams.creating : strings.teams.create}
        </button>
      </form>

      {renaming ? (
        <form className="card form-card form-inline" onSubmit={submitRename}>
          <h2>
            {strings.teams.renameTitle}: {renaming.name}
          </h2>
          <div className="field">
            <label htmlFor="rename-team">{strings.teams.name}</label>
            <input id="rename-team" value={renameValue} onChange={(e) => setRenameValue(e.target.value)} />
          </div>
          <button type="submit" className="button button-primary" disabled={busy || !renameValue.trim()}>
            {busy ? strings.common.saving : strings.common.save}
          </button>
          <button type="button" className="button" onClick={() => setRenaming(null)} disabled={busy}>
            {strings.common.cancel}
          </button>
        </form>
      ) : null}

      <div className="card table-card">
        {loading ? (
          <p className="muted">{strings.common.loading}</p>
        ) : teams.length === 0 ? (
          <p className="muted">{strings.teams.empty}</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>{strings.teams.columns.name}</th>
                  <th>
                    <span className="visually-hidden">{strings.common.actions}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {teams.map((team) => (
                  <tr key={team.id}>
                    <td>{team.name}</td>
                    <td className="cell-right">
                      <button
                        type="button"
                        className="button button-small"
                        onClick={() => {
                          setRenaming(team)
                          setRenameValue(team.name)
                          setError(null)
                        }}
                        disabled={busy}
                      >
                        {strings.teams.rename}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
