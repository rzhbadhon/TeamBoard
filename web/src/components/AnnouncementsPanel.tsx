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
import { Icon } from './Icon'
import { Badge } from './ui/Badge'
import { Button } from './ui/Button'
import { Card } from './ui/Card'
import { EmptyState, ErrorLine, LoadingLine } from './ui/EmptyState'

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

/** Announcement feed with an optional composer. Lives on the Overview. */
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
    <Card
      title={strings.announcements.title}
      info={strings.announcements.composerHint}
      action={
        audiences.length > 0 && !composing ? (
          <Button size="sm" variant="secondary" onClick={startComposing}>
            {strings.dashboard.newAnnouncement}
          </Button>
        ) : undefined
      }
    >
      {error ? <ErrorLine message={error} /> : null}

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
            <Button type="submit" variant="primary" size="sm" disabled={busy || !title.trim() || !body.trim()}>
              {busy ? strings.announcements.posting : strings.announcements.post}
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setComposing(false)}>
              {strings.common.cancel}
            </Button>
          </div>
        </form>
      ) : null}

      {loading ? <LoadingLine /> : null}

      {!loading && items.length === 0 ? (
        <EmptyState
          icon={<Icon name="pin" size={22} />}
          message={strings.announcements.empty}
          actionLabel={audiences.length > 0 ? strings.dashboard.newAnnouncement : undefined}
          onAction={audiences.length > 0 ? startComposing : undefined}
        />
      ) : null}

      {items.length > 0 ? (
        <div className="list">
          {items.slice(0, 4).map((announcement) => (
            <div className="announcement-row" key={announcement.id}>
              <span className="announcement-icon" aria-hidden="true">
                <Icon name="pin" size={16} />
              </span>
              <div className="list-row-text">
                <span className="announcement-title">{announcement.title}</span>
                <span className="announcement-meta">
                  <Badge tone="accent">
                    {audienceLabel(announcement.audience)}
                    {announcement.team_name ? ` · ${announcement.team_name}` : ''}
                  </Badge>
                  <span>{formatDateTime(announcement.created_at)}</span>
                  <span>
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
                </span>
              </div>
            </div>
          ))}
        </div>
      ) : null}
    </Card>
  )
}
