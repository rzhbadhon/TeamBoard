import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { Task, TaskResponse, TaskStatus, TasksResponse, User } from '../api/types'
import { useAuth } from '../auth/context'
import { AnnouncementsPanel } from '../components/AnnouncementsPanel'
import { Modal } from '../components/Modal'
import { PageHeader } from '../components/Page'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { strings } from '../i18n/strings'
import { formatDate, nextStatuses, startOfWeek, todayString } from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

function WeekTaskRow({
  task,
  user,
  onOpen,
  onStatus,
}: {
  task: Task
  user: User
  onOpen: (task: Task) => void
  onStatus: (task: Task, to: TaskStatus) => void
}) {
  const movable = nextStatuses(user, task)
  return (
    <li className="week-row">
      <div className="week-row-main">
        <button type="button" className="link-button" onClick={() => onOpen(task)}>
          {task.title}
        </button>
        <div className="task-meta">
          <span className={`badge badge-status-${task.status}`}>{strings.statuses[task.status]}</span>
          <span className={`badge badge-priority-${task.priority}`}>{strings.priorities[task.priority]}</span>
          {task.due_date ? (
            <span className={task.overdue ? 'text-overdue' : ''}>
              {formatDate(task.due_date)}
              {task.overdue ? ` · ${strings.board.overdue}` : ''}
            </span>
          ) : null}
          {task.status === 'blocked' && task.blocked_reason ? (
            <span className="muted">{task.blocked_reason}</span>
          ) : null}
        </div>
      </div>
      <div className="week-row-actions">
        {movable.map((status) => (
          <button key={status} type="button" className="button button-small" onClick={() => onStatus(task, status)}>
            {strings.statuses[status]}
          </button>
        ))}
      </div>
    </li>
  )
}

export function MyWeekPage() {
  const { user, meta } = useAuth()
  const [searchParams] = useSearchParams()
  const [tasks, setTasks] = useState<Task[]>([])
  const [weekDate, setWeekDate] = useState(searchParams.get('week') ?? todayString())
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [openTask, setOpenTask] = useState<number | null>(() => {
    const raw = searchParams.get('task')
    return raw ? Number(raw) : null
  })
  const [blockTarget, setBlockTarget] = useState<Task | null>(null)
  const [blockReason, setBlockReason] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await apiRequest<TasksResponse>(`/tasks?week=${weekDate}`)
      setTasks(res.tasks)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [weekDate])

  useEffect(() => {
    void load()
  }, [load])

  if (!user) return null

  const moveTask = async (task: Task, to: TaskStatus, reason = '') => {
    setError(null)
    try {
      const res = await apiRequest<TaskResponse>(`/tasks/${task.id}/status`, {
        method: 'POST',
        body: JSON.stringify({ status: to, blocked_reason: reason }),
      })
      setTasks((current) => current.map((t) => (t.id === res.task.id ? res.task : t)))
      setBlockTarget(null)
      setBlockReason('')
    } catch (err) {
      setError(message(err))
    }
  }

  const requestStatus = (task: Task, to: TaskStatus) => {
    if (to === 'blocked') {
      setBlockTarget(task)
      setBlockReason('')
      return
    }
    void moveTask(task, to)
  }

  const weekStart = startOfWeek(weekDate, meta?.week_start ?? 'sunday')
  const thisWeek = tasks.filter((task) => task.week_start === weekStart)
  const carriedOver = tasks.filter((task) => task.week_start < weekStart && task.status !== 'done')

  const renderList = (list: Task[]) => (
    <ul className="week-list">
      {list.map((task) => (
        <WeekTaskRow
          key={task.id}
          task={task}
          user={user}
          onOpen={(t) => setOpenTask(t.id)}
          onStatus={requestStatus}
        />
      ))}
    </ul>
  )

  return (
    <div className="page page-narrow-wide">
      <PageHeader
        title={strings.pages.myWeek.title}
        subtitle={strings.pages.myWeek.subtitle}
        actions={
          <label className="filter-field">
            <span>{strings.week.filterWeek}</span>
            <input type="date" value={weekDate} onChange={(e) => setWeekDate(e.target.value)} />
          </label>
        }
      />

      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      {loading ? <p className="muted">{strings.common.loading}</p> : null}

      {!loading ? (
        <>
          <section className="card week-card">
            <h2>{strings.week.thisWeek}</h2>
            {thisWeek.length === 0 ? <p className="muted">{strings.week.nothing}</p> : renderList(thisWeek)}
          </section>

          <section className="card week-card">
            <h2>{strings.week.carriedOver}</h2>
            {carriedOver.length === 0 ? (
              <p className="muted">{strings.week.nothing}</p>
            ) : (
              renderList(carriedOver)
            )}
          </section>

          <AnnouncementsPanel />
        </>
      ) : null}

      {blockTarget ? (
        <Modal title={strings.board.dropBlockedTitle} onClose={() => setBlockTarget(null)}>
          <form
            className="block-form"
            onSubmit={(event) => {
              event.preventDefault()
              void moveTask(blockTarget, 'blocked', blockReason)
            }}
          >
            <p className="muted">{strings.board.dropBlockedHint}</p>
            <div className="field">
              <label htmlFor="week-block-reason">{strings.board.blockedReason}</label>
              <input
                id="week-block-reason"
                value={blockReason}
                placeholder={strings.board.reasonPlaceholder}
                onChange={(e) => setBlockReason(e.target.value)}
                autoFocus
              />
            </div>
            <div className="form-actions">
              <button type="submit" className="button button-primary" disabled={!blockReason.trim()}>
                {strings.board.confirmBlock}
              </button>
              <button type="button" className="button" onClick={() => setBlockTarget(null)}>
                {strings.common.cancel}
              </button>
            </div>
          </form>
        </Modal>
      ) : null}

      {openTask !== null ? (
        <TaskDetailsPanel
          taskId={openTask}
          onClose={() => setOpenTask(null)}
          onChanged={() => void load()}
        />
      ) : null}
    </div>
  )
}
