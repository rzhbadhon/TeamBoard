import { useCallback, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { Task, TaskResponse, TaskStatus, TasksResponse } from '../api/types'
import { useAuth } from '../auth/context'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { Badge, PriorityChip, StatusChip } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card } from '../components/ui/Card'
import { MiniProgress } from '../components/ui/Charts'
import { EmptyState, ErrorLine, LoadingLine } from '../components/ui/EmptyState'
import { StatCard } from '../components/ui/StatCard'
import { strings } from '../i18n/strings'
import {
  canChangeStatus,
  formatShortDate,
  nextStatuses,
  shiftDate,
  startOfWeek,
  todayString,
  weekLabel,
} from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

function greeting(now: Date): string {
  const hour = now.getHours()
  if (hour < 12) return strings.week.goodMorning
  if (hour < 18) return strings.week.goodAfternoon
  return strings.week.goodEvening
}

interface DayGroup {
  key: string
  label: string
  tasks: Task[]
}

/** Member home: greeting, three numbers, tasks grouped by day, one-click moves. */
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
  const [moveOpen, setMoveOpen] = useState<number | null>(null)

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

  const weekStart = startOfWeek(weekDate, meta?.week_start ?? 'sunday')

  const groups = useMemo<DayGroup[]>(() => {
    const open = tasks.filter((task) => task.status !== 'done')
    const buckets = new Map<string, Task[]>()
    for (const task of open) {
      const key = task.due_date ? task.due_date.slice(0, 10) : 'none'
      const list = buckets.get(key) ?? []
      list.push(task)
      buckets.set(key, list)
    }
    return Array.from(buckets.entries())
      .sort(([a], [b]) => (a === 'none' ? 1 : b === 'none' ? -1 : a.localeCompare(b)))
      .map(([key, list]) => ({
        key,
        label: key === 'none' ? strings.week.noDueDate : formatShortDate(key),
        tasks: list,
      }))
  }, [tasks])

  if (!user) return null

  const open = tasks.filter((task) => task.status !== 'done').length
  const done = tasks.filter((task) => task.status === 'done').length
  const today = todayString()
  const soon = tasks.filter(
    (task) => task.status !== 'done' && task.due_date !== null && task.due_date >= today,
  ).length
  const overdue = tasks.filter((task) => task.overdue).length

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
      setMoveOpen(null)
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

  return (
    <div className="page page-narrow-wide">
      <header className="page-header">
        <div className="greeting">
          <h1 className="page-title">
            {greeting(new Date())}, {user.display_name.split(/\s+/)[0]}
          </h1>
          <p className="page-subtitle">
            {strings.week.thisWeek} · {weekLabel(weekStart)}
          </p>
        </div>
        <div className="page-actions">
          <div className="week-switcher">
            <button
              type="button"
              className="week-switcher-button"
              aria-label={strings.week.filterWeek}
              onClick={() => setWeekDate(shiftDate(weekDate, -7))}
            >
              <Icon name="chevron-left" size={16} />
            </button>
            <span className="week-switcher-label">{weekLabel(weekStart)}</span>
            <button
              type="button"
              className="week-switcher-button"
              aria-label={strings.week.filterWeek}
              onClick={() => setWeekDate(shiftDate(weekDate, 7))}
            >
              <Icon name="chevron-right" size={16} />
            </button>
          </div>
        </div>
      </header>

      {error ? <ErrorLine message={error} /> : null}

      <div className="week-stats">
        <StatCard
          label={strings.week.myOpen}
          value={open}
          tone="blue"
          icon={<Icon name="board" size={18} />}
          footer={strings.dashboard.doneOfTotal(done, tasks.length)}
          visual={<MiniProgress value={done} max={Math.max(1, tasks.length)} tone="blue" label={strings.week.myOpen} />}
          onDetails={() => setWeekDate(todayString())}
          detailsLabel={strings.common.seeDetails}
        />
        <StatCard
          label={strings.week.dueSoon}
          value={soon}
          tone="green"
          icon={<Icon name="calendar" size={18} />}
          footer={strings.dashboard.weekOf}
          visual={<MiniProgress value={soon} max={Math.max(1, tasks.length)} tone="green" label={strings.week.dueSoon} />}
          onDetails={() => setWeekDate(todayString())}
          detailsLabel={strings.common.seeDetails}
        />
        <StatCard
          label={strings.buckets.overdue}
          value={overdue}
          tone="red"
          icon={<Icon name="clock" size={18} />}
          footer={strings.board.overdue}
          visual={<MiniProgress value={overdue} max={Math.max(1, tasks.length)} tone="red" label={strings.buckets.overdue} />}
          onDetails={() => setWeekDate(todayString())}
          detailsLabel={strings.common.seeDetails}
        />
      </div>

      {loading ? <LoadingLine /> : null}

      {!loading && groups.length === 0 ? (
        <Card>
          <EmptyState
            icon={<Icon name="check-circle" size={22} />}
            message={strings.week.nothing}
            actionLabel={strings.sidebar.openBoard}
            onAction={() => setWeekDate(todayString())}
          />
        </Card>
      ) : null}

      {!loading && groups.length > 0 ? (
        <div className="week-grid">
          {groups.map((group) => (
            <Card key={group.key} title={group.label} subtitle={`${group.tasks.length} ${strings.board.taskCount}`}>
              <div className="week-group">
                {group.tasks.map((task) => {
                  const movable = nextStatuses(user, task)
                  return (
                    <div className="week-row" key={task.id}>
                      <div className="week-row-main">
                        <button type="button" className="link-button" onClick={() => setOpenTask(task.id)}>
                          {task.title}
                        </button>
                        <div className="week-row-meta">
                          <StatusChip status={task.status} overdue={task.overdue} />
                          <PriorityChip priority={task.priority} />
                          {task.due_date ? (
                            <span className={task.overdue ? 'task-due-overdue' : ''}>
                              {formatShortDate(task.due_date)}
                            </span>
                          ) : null}
                          {task.status === 'blocked' && task.blocked_reason ? <span>{task.blocked_reason}</span> : null}
                          {task.comments_count > 0 ? (
                            <span>
                              <Icon name="paperclip" size={12} /> {task.comments_count}
                            </span>
                          ) : null}
                        </div>
                      </div>
                      <div className="week-row-actions">
                        {movable.length > 0 ? (
                          <div className="move-menu-wrap">
                            <Button
                              size="sm"
                              variant="secondary"
                              aria-expanded={moveOpen === task.id}
                              iconRight={<Icon name="chevron-down" size={14} />}
                              onClick={() => setMoveOpen(moveOpen === task.id ? null : task.id)}
                            >
                              {strings.board.mobileMove}
                            </Button>
                            {moveOpen === task.id ? (
                              <div className="move-menu">
                                {movable.map((status) => (
                                  <button
                                    key={status}
                                    type="button"
                                    className="move-menu-item"
                                    onClick={() => {
                                      if (canChangeStatus(user, task, status)) requestStatus(task, status)
                                    }}
                                  >
                                    <span className={`column-dot column-dot-${status}`} aria-hidden="true" />
                                    {strings.statuses[status]}
                                  </button>
                                ))}
                              </div>
                            ) : null}
                          </div>
                        ) : task.status === 'review' ? (
                          <Badge tone="violet">{strings.week.inReview}</Badge>
                        ) : null}
                      </div>
                    </div>
                  )
                })}
              </div>
            </Card>
          ))}
        </div>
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
              <Button type="submit" variant="primary" disabled={!blockReason.trim()}>
                {strings.board.confirmBlock}
              </Button>
              <Button variant="ghost" onClick={() => setBlockTarget(null)}>
                {strings.common.cancel}
              </Button>
            </div>
          </form>
        </Modal>
      ) : null}

      {openTask !== null ? (
        <TaskDetailsPanel taskId={openTask} onClose={() => setOpenTask(null)} onChanged={() => void load()} />
      ) : null}
    </div>
  )
}
