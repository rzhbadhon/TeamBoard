import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { apiRequest } from '../api/client'
import type {
  Announcement,
  AnnouncementAudience,
  AnnouncementsResponse,
  Team,
  TeamsResponse,
} from '../api/types'
import { useAuth } from '../auth/context'
import { strings } from '../i18n/strings'
import { postableAudiences } from '../lib/announcements'
import { formatDateTime } from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

function audienceLabel(audience: AnnouncementAudience): string {
  switch (audience) {
    case 'team':
      return strings.announcements.audienceTeam
    case 'leads':
      return strings.announcements.audienceLeads
    default:
      return strings.announcements.audienceEveryone
  }
}

/** Announcement feed with an optional composer, shared by Overview, Board and My week. */
export function AnnouncementsPanel() {
  const { user } = useAuth()
  const [items, setItems] = useState<Announcement[]>([])
  const [teams, setTeams] = useState<Team[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [composing, setComposing] = useState(false)
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [audience, setAudience] = useState<AnnouncementAudience>('everyone')
  const [teamId, setTeamId] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      const [announcements, teamList] = await Promise.all([
        apiRequest<AnnouncementsResponse>('/announcements'),
        apiRequest<TeamsResponse>('/teams'),
      ])
      setItems(announcements.announcements)
      setTeams(teamList.teams)
      setError(null)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  if (!user) return null
  const audiences = postableAudiences(user.role)

  const startComposing = () => {
    setComposing(true)
    setAudience(audiences[0] ?? 'everyone')
    setTeamId(user.team_id ? String(user.team_id) : teams.length > 0 ? String(teams[0].id) : '')
    setError(null)
  }

  const post = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await apiRequest('/announcements', {
        method: 'POST',
        body: JSON.stringify({
          title,
          body,
          audience,
          team_id: audience === 'team' ? Number(teamId) : null,
        }),
      })
      setTitle('')
      setBody('')
      setComposing(false)
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const markSeen = async (id: number) => {
    try {
      await apiRequest<void>(`/announcements/${id}/read`, { method: 'POST' })
      await load()
    } catch (err) {
      setError(message(err))
    }
  }

  return (
    <section className="card announcements-card">
      <div className="panel-header">
        <h2>{strings.announcements.title}</h2>
        {audiences.length > 0 && !composing ? (
          <button type="button" className="button button-small" onClick={startComposing}>
            {strings.announcements.new}
          </button>
        ) : null}
      </div>

      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      {composing ? (
        <form className="announcement-form" onSubmit={post}>
          <div className="field">
            <label htmlFor="ann-title">{strings.announcements.postTitle}</label>
            <input id="ann-title" value={title} onChange={(e) => setTitle(e.target.value)} />
          </div>
          <div className="field">
            <label htmlFor="ann-body">{strings.announcements.postBody}</label>
            <textarea id="ann-body" rows={3} value={body} onChange={(e) => setBody(e.target.value)} />
          </div>
          <div className="field-row">
            <div className="field">
              <label htmlFor="ann-audience">{strings.announcements.audience}</label>
              <select
                id="ann-audience"
                value={audience}
                onChange={(e) => setAudience(e.target.value as AnnouncementAudience)}
              >
                {audiences.map((option) => (
                  <option key={option} value={option}>
                    {audienceLabel(option)}
                  </option>
                ))}
              </select>
            </div>
            {audience === 'team' ? (
              <div className="field">
                <label htmlFor="ann-team">{strings.announcements.team}</label>
                <select
                  id="ann-team"
                  value={teamId}
                  onChange={(e) => setTeamId(e.target.value)}
                  disabled={user.role === 'lead'}
                >
                  {teams.map((team) => (
                    <option key={team.id} value={team.id}>
                      {team.name}
                    </option>
                  ))}
                </select>
              </div>
            ) : null}
          </div>
          <div className="form-actions">
            <button
              type="submit"
              className="button button-primary button-small"
              disabled={busy || !title.trim() || !body.trim()}
            >
              {busy ? strings.announcements.posting : strings.announcements.post}
            </button>
            <button type="button" className="button button-small" onClick={() => setComposing(false)}>
              {strings.common.cancel}
            </button>
          </div>
        </form>
      ) : null}

      {loading ? (
        <p className="muted">{strings.common.loading}</p>
      ) : items.length === 0 ? (
        <p className="muted">{strings.announcements.empty}</p>
      ) : (
        <ul className="announcement-list">
          {items.map((announcement) => (
            <li key={announcement.id} className="announcement">
              <div className="announcement-header">
                <strong>{announcement.title}</strong>
                <span className="muted small">{formatDateTime(announcement.created_at)}</span>
              </div>
              <p className="announcement-body">{announcement.body}</p>
              <div className="announcement-meta">
                <span className="badge badge-neutral">
                  {audienceLabel(announcement.audience)}
                  {announcement.team_name ? ` · ${announcement.team_name}` : ''}
                </span>
                <span className="muted small">{announcement.author_name}</span>
                <span className="muted small">
                  {strings.announcements.seenBy} {announcement.seen_by}
                </span>
                {!announcement.seen_by_me ? (
                  <button
                    type="button"
                    className="link-button small"
                    onClick={() => void markSeen(announcement.id)}
                  >
                    {strings.announcements.markSeen}
                  </button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
