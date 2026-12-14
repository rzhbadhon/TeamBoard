import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { Dashboard } from '../api/types'
import { AnnouncementsPanel } from '../components/AnnouncementsPanel'
import { PageHeader } from '../components/Page'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { strings } from '../i18n/strings'
import { formatDate, todayString } from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

/** Viewer/admin home: totals, team progress, attention list, announcements. */
export function OverviewPage() {
  const [weekDate, setWeekDate] = useState(todayString())
  const [data, setData] = useState<Dashboard | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [openTask, setOpenTask] = useState<number | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      setData(await apiRequest<Dashboard>(`/dashboard?week=${weekDate}`))
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [weekDate])

  useEffect(() => {
    void load()
  }, [load])

  const stats = data
    ? [
        { bucket: 'done', label: strings.buckets.done, value: data.totals.done },
        { bucket: 'in_progress', label: strings.buckets.in_progress, value: data.totals.in_progress },
        { bucket: 'blocked', label: strings.buckets.blocked, value: data.totals.blocked },
        { bucket: 'overdue', label: strings.buckets.overdue, value: data.totals.overdue },
      ]
    : []

  return (
    <div className="page">
      <PageHeader
        title={strings.pages.overview.title}
        subtitle={strings.pages.overview.subtitle}
        actions={
          <label className="filter-field">
            <span>{strings.dashboard.weekOf}</span>
            <input type="date" value={weekDate} onChange={(e) => setWeekDate(e.target.value)} />
          </label>
        }
      />

      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      {loading && !data ? <p className="muted">{strings.common.loading}</p> : null}

      {data ? (
        <>
          <div className="stat-grid">
            {stats.map((stat) => (
              <Link
                key={stat.bucket}
                to={`/board?week=${data.week_start}&bucket=${stat.bucket}`}
                className={`stat-card card stat-${stat.bucket}`}
              >
                <span className="stat-label">{stat.label}</span>
                <span className="stat-value">{stat.value}</span>
              </Link>
            ))}
          </div>

          <div className="overview-grid">
            <div className="overview-left">
              <section className="card panel">
                <h2>{strings.dashboard.teamProgress}</h2>
                {data.teams.length === 0 ? (
                  <p className="muted">{strings.dashboard.noTasks}</p>
                ) : (
                  <ul className="team-progress-list">
                    {data.teams.map((team) => {
                      const pct = team.total > 0 ? Math.round((team.done / team.total) * 100) : 0
                      return (
                        <li key={team.team_id} className="team-progress">
                          <div className="team-progress-header">
                            <span>{team.team_name}</span>
                            <span className="muted small">
                              {team.done}/{team.total} · {pct}%
                            </span>
                          </div>
                          <div className="progress-track" role="img" aria-label={`${team.team_name}: ${pct}% done`}>
                            <div className="progress-fill" style={{ width: `${pct}%` }} />
                          </div>
                        </li>
                      )
                    })}
                  </ul>
                )}
              </section>

              <section className="card panel">
                <h2>{strings.dashboard.needsAttention}</h2>
                {data.needs_attention.length === 0 ? (
                  <p className="muted">{strings.dashboard.noAttention}</p>
                ) : (
                  <ul className="attention-list">
                    {data.needs_attention.map((task) => (
                      <li key={task.id} className="attention-item">
                        <button type="button" className="link-button" onClick={() => setOpenTask(task.id)}>
                          {task.title}
                        </button>
                        <div className="task-meta">
                          <span className={`badge badge-status-${task.status}`}>{strings.statuses[task.status]}</span>
                          <span>{task.team_name}</span>
                          <span>{task.assignee_name}</span>
                          {task.overdue ? (
                            <span className="text-overdue">
                              {strings.board.overdue}
                              {task.due_date ? ` · ${formatDate(task.due_date)}` : ''}
                            </span>
                          ) : null}
                          {task.status === 'blocked' && task.blocked_reason ? (
                            <span className="muted">{task.blocked_reason}</span>
                          ) : null}
                        </div>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            </div>

            <AnnouncementsPanel />
          </div>
        </>
      ) : null}

      {openTask !== null ? (
        <TaskDetailsPanel taskId={openTask} onClose={() => setOpenTask(null)} onChanged={() => void load()} />
      ) : null}
    </div>
  )
}
