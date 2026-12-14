import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { apiRequest } from '../api/client'
import type { Role, Team, TeamsResponse, User, UserResponse, UsersResponse } from '../api/types'
import { PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'

const roles: Role[] = ['admin', 'lead', 'member', 'viewer']

interface PersonForm {
  username: string
  displayName: string
  password: string
  role: Role
  teamId: string
}

const emptyForm: PersonForm = {
  username: '',
  displayName: '',
  password: '',
  role: 'member',
  teamId: '',
}

function roleNeedsTeam(role: Role): boolean {
  return role === 'lead' || role === 'member'
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

export function PeoplePage() {
  const [users, setUsers] = useState<User[]>([])
  const [teams, setTeams] = useState<Team[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const [creating, setCreating] = useState(false)
  const [createForm, setCreateForm] = useState<PersonForm>(emptyForm)
  const [editing, setEditing] = useState<User | null>(null)
  const [editForm, setEditForm] = useState<PersonForm>(emptyForm)
  const [resetting, setResetting] = useState<User | null>(null)
  const [resetPassword, setResetPassword] = useState('')

  const load = useCallback(async () => {
    try {
      const [usersRes, teamsRes] = await Promise.all([
        apiRequest<UsersResponse>('/users'),
        apiRequest<TeamsResponse>('/teams'),
      ])
      setUsers(usersRes.users)
      setTeams(teamsRes.teams)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const clearPanels = () => {
    setCreating(false)
    setEditing(null)
    setResetting(null)
    setResetPassword('')
    setError(null)
  }

  const submitCreate = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await apiRequest<UserResponse>('/users', {
        method: 'POST',
        body: JSON.stringify({
          username: createForm.username,
          display_name: createForm.displayName,
          password: createForm.password,
          role: createForm.role,
          team_id: roleNeedsTeam(createForm.role) && createForm.teamId ? Number(createForm.teamId) : null,
        }),
      })
      clearPanels()
      setCreateForm(emptyForm)
      setNotice(strings.people.created)
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const startEdit = (user: User) => {
    setCreating(false)
    setResetting(null)
    setError(null)
    setEditing(user)
    setEditForm({
      username: user.username,
      displayName: user.display_name,
      password: '',
      role: user.role,
      teamId: user.team_id ? String(user.team_id) : '',
    })
  }

  const submitEdit = async (event: FormEvent) => {
    event.preventDefault()
    if (!editing) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<UserResponse>(`/users/${editing.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          display_name: editForm.displayName,
          role: editForm.role,
          team_id: roleNeedsTeam(editForm.role) && editForm.teamId ? Number(editForm.teamId) : null,
        }),
      })
      clearPanels()
      setNotice(strings.people.updated)
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const submitReset = async (event: FormEvent) => {
    event.preventDefault()
    if (!resetting) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<void>(`/users/${resetting.id}/reset-password`, {
        method: 'POST',
        body: JSON.stringify({ new_password: resetPassword }),
      })
      clearPanels()
      setNotice(strings.people.updated)
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const toggleDisabled = async (user: User) => {
    const question = user.disabled ? strings.people.enableConfirm : strings.people.disableConfirm
    if (!window.confirm(question)) return
    setBusy(true)
    setError(null)
    try {
      const action = user.disabled ? 'enable' : 'disable'
      const res = await apiRequest<UserResponse>(`/users/${user.id}/${action}`, { method: 'POST' })
      setUsers((current) => current.map((u) => (u.id === res.user.id ? res.user : u)))
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const teamOptions = (selected: string, onSelect: (value: string) => void, disabled: boolean) => (
    <select value={selected} onChange={(e) => onSelect(e.target.value)} disabled={disabled}>
      <option value="">{strings.people.fields.teamPlaceholder}</option>
      {teams.map((team) => (
        <option key={team.id} value={team.id}>
          {team.name}
        </option>
      ))}
    </select>
  )

  return (
    <div className="page">
      <PageHeader
        title={strings.pages.people.title}
        subtitle={strings.pages.people.subtitle}
        actions={
          <button
            type="button"
            className="button button-primary"
            onClick={() => {
              clearPanels()
              setCreateForm(emptyForm)
              setCreating(true)
            }}
          >
            {strings.people.add}
          </button>
        }
      />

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

      {creating ? (
        <form className="card form-card" onSubmit={submitCreate}>
          <h2>{strings.people.addTitle}</h2>
          <div className="field">
            <label htmlFor="create-username">{strings.people.fields.username}</label>
            <input
              id="create-username"
              autoComplete="off"
              value={createForm.username}
              onChange={(e) => setCreateForm({ ...createForm, username: e.target.value })}
            />
            <span className="field-hint">{strings.people.fields.usernameHint}</span>
          </div>
          <div className="field">
            <label htmlFor="create-name">{strings.people.fields.displayName}</label>
            <input
              id="create-name"
              value={createForm.displayName}
              onChange={(e) => setCreateForm({ ...createForm, displayName: e.target.value })}
            />
          </div>
          <div className="field">
            <label htmlFor="create-password">{strings.people.fields.password}</label>
            <input
              id="create-password"
              type="password"
              autoComplete="new-password"
              value={createForm.password}
              onChange={(e) => setCreateForm({ ...createForm, password: e.target.value })}
            />
            <span className="field-hint">{strings.people.fields.passwordHint}</span>
          </div>
          <div className="field-row">
            <div className="field">
              <label htmlFor="create-role">{strings.people.fields.role}</label>
              <select
                id="create-role"
                value={createForm.role}
                onChange={(e) =>
                  setCreateForm({
                    ...createForm,
                    role: e.target.value as Role,
                    teamId: roleNeedsTeam(e.target.value as Role) ? createForm.teamId : '',
                  })
                }
              >
                {roles.map((role) => (
                  <option key={role} value={role}>
                    {strings.roles[role]}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label htmlFor="create-team">{strings.people.fields.team}</label>
              {teamOptions(createForm.teamId, (value) => setCreateForm({ ...createForm, teamId: value }), !roleNeedsTeam(createForm.role))}
            </div>
          </div>
          <div className="form-actions">
            <button type="submit" className="button button-primary" disabled={busy}>
              {busy ? strings.common.saving : strings.common.save}
            </button>
            <button type="button" className="button" onClick={clearPanels} disabled={busy}>
              {strings.common.cancel}
            </button>
          </div>
        </form>
      ) : null}

      {editing ? (
        <form className="card form-card" onSubmit={submitEdit}>
          <h2>
            {strings.people.editTitle}: {editing.username}
          </h2>
          <div className="field">
            <label htmlFor="edit-name">{strings.people.fields.displayName}</label>
            <input
              id="edit-name"
              value={editForm.displayName}
              onChange={(e) => setEditForm({ ...editForm, displayName: e.target.value })}
            />
          </div>
          <div className="field-row">
            <div className="field">
              <label htmlFor="edit-role">{strings.people.fields.role}</label>
              <select
                id="edit-role"
                value={editForm.role}
                onChange={(e) =>
                  setEditForm({
                    ...editForm,
                    role: e.target.value as Role,
                    teamId: roleNeedsTeam(e.target.value as Role) ? editForm.teamId : '',
                  })
                }
              >
                {roles.map((role) => (
                  <option key={role} value={role}>
                    {strings.roles[role]}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label htmlFor="edit-team">{strings.people.fields.team}</label>
              {teamOptions(editForm.teamId, (value) => setEditForm({ ...editForm, teamId: value }), !roleNeedsTeam(editForm.role))}
            </div>
          </div>
          <div className="form-actions">
            <button type="submit" className="button button-primary" disabled={busy}>
              {busy ? strings.common.saving : strings.common.save}
            </button>
            <button type="button" className="button" onClick={clearPanels} disabled={busy}>
              {strings.common.cancel}
            </button>
          </div>
        </form>
      ) : null}

      {resetting ? (
        <form className="card form-card" onSubmit={submitReset}>
          <h2>
            {strings.people.resetTitle}: {resetting.username}
          </h2>
          <p className="muted">{strings.people.resetHint}</p>
          <div className="field">
            <label htmlFor="reset-password">{strings.people.newPassword}</label>
            <input
              id="reset-password"
              type="password"
              autoComplete="new-password"
              value={resetPassword}
              onChange={(e) => setResetPassword(e.target.value)}
            />
          </div>
          <div className="form-actions">
            <button type="submit" className="button button-primary" disabled={busy}>
              {busy ? strings.people.resetting : strings.people.reset}
            </button>
            <button type="button" className="button" onClick={clearPanels} disabled={busy}>
              {strings.common.cancel}
            </button>
          </div>
        </form>
      ) : null}

      <div className="card table-card">
        {loading ? (
          <p className="muted">{strings.common.loading}</p>
        ) : users.length === 0 ? (
          <div className="empty-state">
            <p className="muted">{strings.people.empty}</p>
            <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
              {strings.people.add}
            </button>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>{strings.people.columns.name}</th>
                  <th>{strings.people.columns.username}</th>
                  <th>{strings.people.columns.role}</th>
                  <th>{strings.people.columns.team}</th>
                  <th>{strings.people.columns.status}</th>
                  <th>
                    <span className="visually-hidden">{strings.common.actions}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {users.map((user) => (
                  <tr key={user.id} className={user.disabled ? 'row-disabled' : ''}>
                    <td>{user.display_name}</td>
                    <td className="mono">{user.username}</td>
                    <td>
                      <span className="badge badge-neutral">{strings.roles[user.role]}</span>
                    </td>
                    <td>{user.team_name || strings.common.none}</td>
                    <td>
                      <span className={`badge ${user.disabled ? 'badge-danger' : 'badge-success'}`}>
                        {user.disabled ? strings.common.disabled : strings.common.active}
                      </span>
                    </td>
                    <td>
                      <div className="row-actions">
                        <button type="button" className="button button-small" onClick={() => startEdit(user)} disabled={busy}>
                          {strings.common.edit}
                        </button>
                        <button
                          type="button"
                          className="button button-small"
                          onClick={() => {
                            setCreating(false)
                            setEditing(null)
                            setError(null)
                            setResetting(user)
                            setResetPassword('')
                          }}
                          disabled={busy}
                        >
                          {strings.people.reset}
                        </button>
                        <button
                          type="button"
                          className={`button button-small ${user.disabled ? '' : 'button-danger-ghost'}`}
                          onClick={() => void toggleDisabled(user)}
                          disabled={busy}
                        >
                          {user.disabled ? strings.people.enable : strings.people.disable}
                        </button>
                      </div>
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
