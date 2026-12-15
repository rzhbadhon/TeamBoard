import { DndContext, MouseSensor, useSensor, useSensors } from '@dnd-kit/core'
import type { DragEndEvent } from '@dnd-kit/core'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type {
  PeopleResponse,
  Task,
  TaskResponse,
  TaskStatus,
  Team,
  TeamsResponse,
  User,
} from '../api/types'
import { useAuth } from '../auth/context'
import { BoardColumn } from '../components/BoardColumn'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { NewTaskForm } from '../components/NewTaskForm'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { Avatar, AvatarStack } from '../components/ui/Avatar'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { ErrorLine, LoadingLine } from '../components/ui/EmptyState'
import { strings } from '../i18n/strings'
import {
  canChangeStatus,
  canCreateTask,
  groupByStatus,
  shiftDate,
  startOfWeek,
  taskStatuses,
  todayString,
  weekLabel,
} from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

const bucketLabels: Record<string, string> = {
  done: strings.buckets.done,
  in_progress: strings.buckets.in_progress,
  blocked: strings.buckets.blocked,
  overdue: strings.buckets.overdue,
}

/** Lead home and the shared board: five columns, week switcher, person filter. */
export function TeamBoardPage() {
  const { user, meta } = useAuth()
  const [searchParams] = useSearchParams()
  const [teams, setTeams] = useState<Team[]>([])
  const [people, setPeople] = useState<User[]>([])
  const [tasks, setTasks] = useState<Task[]>([])
  const [teamId, setTeamId] = useState<number | null>(null)
  const [personId, setPersonId] = useState(searchParams.get('person') ?? '')
  const [weekDate, setWeekDate] = useState(searchParams.get('week') ?? todayString())
  const [bucket, setBucket] = useState(searchParams.get('bucket') ?? '')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [openTask, setOpenTask] = useState<number | null>(() => {
    const raw = searchParams.get('task')
    return raw ? Number(raw) : null
  })
  const [creating, setCreating] = useState(false)
  const [blockTarget, setBlockTarget] = useState<Task | null>(null)
  const [blockReason, setBlockReason] = useState('')
  const [personMenuOpen, setPersonMenuOpen] = useState(false)
  const [mobileStatus, setMobileStatus] = useState<TaskStatus>('todo')

  // Leads only ever see their own team; everyone else can pick.
  useEffect(() => {
    if (user?.role === 'lead' && user.team_id !== null) setTeamId(user.team_id)
  }, [user])

  useEffect(() => {
    const bootstrap = async () => {
      try {
        const [teamsRes, peopleRes] = await Promise.all([
          apiRequest<TeamsResponse>('/teams'),
          apiRequest<PeopleResponse>('/people'),
        ])
        setTeams(teamsRes.teams)
        setPeople(peopleRes.people)
      } catch (err) {
        setError(message(err))
      }
    }
    void bootstrap()
  }, [])

  const loadTasks = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const params = new URLSearchParams()
      if (teamId !== null) params.set('team_id', String(teamId))
      if (personId) params.set('assignee_id', personId)
      if (weekDate) params.set('week', weekDate)
      if (bucket) params.set('bucket', bucket)
      const res = await apiRequest<{ tasks: Task[] }>(`/tasks?${params.toString()}`)
      setTasks(res.tasks)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [bucket, personId, teamId, weekDate])

  useEffect(() => {
    void loadTasks()
  }, [loadTasks])

  const sensors = useSensors(useSensor(MouseSensor, { activationConstraint: { distance: 8 } }))

  if (!user) return null

  const weekStart = startOfWeek(weekDate, meta?.week_start ?? 'sunday')
  const groups = groupByStatus(tasks)
  const canCreate = canCreateTask(user, teamId)
  const isReadOnly = user.role === 'viewer'
  const teamPeople = people.filter((person) => (teamId === null ? true : person.team_id === teamId))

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

  const onDragEnd = (event: DragEndEvent) => {
    const taskId = Number(event.active.id)
    const to = event.over?.id as TaskStatus | undefined
    const task = tasks.find((t) => t.id === taskId)
    if (!task || !to || task.status === to) return
    if (!canChangeStatus(user, task, to)) return
    requestStatus(task, to)
  }

  return (
    <div className="page">
      <header className="page-header">
        <div>
          <h1 className="page-title">{strings.pages.board.title}</h1>
          <p className="page-subtitle">{strings.pages.board.subtitle}</p>
        </div>
      </header>

      <div className="board-header">
        <div className="board-filters">
          <div className="week-switcher">
            <button
              type="button"
              className="week-switcher-button"
              aria-label={strings.dashboard.weekOf}
              onClick={() => setWeekDate(shiftDate(weekDate, -7))}
            >
              <Icon name="chevron-left" size={16} />
            </button>
            <span className="week-switcher-label">{weekLabel(weekStart)}</span>
            <button
              type="button"
              className="week-switcher-button"
              aria-label={strings.dashboard.weekOf}
              onClick={() => setWeekDate(shiftDate(weekDate, 7))}
            >
              <Icon name="chevron-right" size={16} />
            </button>
          </div>

          <div className="move-menu-wrap">
            <button
              type="button"
              className="person-filter"
              aria-expanded={personMenuOpen}
              onClick={() => setPersonMenuOpen((open) => !open)}
            >
              <AvatarStack names={teamPeople.map((person) => person.display_name)} />
              {personId
                ? teamPeople.find((person) => String(person.id) === personId)?.display_name ?? strings.board.filterPerson
                : strings.board.allPeople}
            </button>
            {personMenuOpen ? (
              <div className="person-menu">
                <button
                  type="button"
                  className={`person-menu-item${personId === '' ? ' person-menu-item-active' : ''}`}
                  onClick={() => {
                    setPersonId('')
                    setPersonMenuOpen(false)
                  }}
                >
                  {strings.board.allPeople}
                </button>
                {teamPeople.map((person) => (
                  <button
                    key={person.id}
                    type="button"
                    className={`person-menu-item${personId === String(person.id) ? ' person-menu-item-active' : ''}`}
                    onClick={() => {
                      setPersonId(String(person.id))
                      setPersonMenuOpen(false)
                    }}
                  >
                    <Avatar name={person.display_name} size={24} />
                    {person.display_name}
                  </button>
                ))}
              </div>
            ) : null}
          </div>

          {user.role === 'admin' || user.role === 'viewer' ? (
            <select
              className="filter-select"
              aria-label={strings.board.filterTeam}
              value={teamId ?? ''}
              onChange={(event) => setTeamId(event.target.value ? Number(event.target.value) : null)}
            >
              <option value="">{strings.board.allTeams}</option>
              {teams.map((team) => (
                <option key={team.id} value={team.id}>
                  {team.name}
                </option>
              ))}
            </select>
          ) : null}

          {bucket && bucketLabels[bucket] ? (
            <Badge tone="blue">
              {bucketLabels[bucket]}
              <button
                type="button"
                className="filter-chip-clear"
                aria-label={strings.common.close}
                onClick={() => setBucket('')}
              >
                ×
              </button>
            </Badge>
          ) : null}
          {isReadOnly ? <Badge tone="grey">{strings.board.readOnly}</Badge> : null}
        </div>

        <div className="board-header-actions">
          {canCreate ? (
            <Button variant="primary" icon={<Icon name="plus" size={16} />} onClick={() => setCreating(true)}>
              {strings.board.newTask}
            </Button>
          ) : null}
        </div>
      </div>

      {error ? <ErrorLine message={error} /> : null}
      {loading ? <LoadingLine /> : null}

      {!loading ? (
        <DndContext sensors={sensors} onDragEnd={onDragEnd}>
          <div className="mobile-status-tabs" role="tablist" aria-label={strings.nav.board}>
            {taskStatuses.map((status) => (
              <button
                key={status}
                type="button"
                role="tab"
                aria-selected={mobileStatus === status}
                className={`mobile-status-tab${mobileStatus === status ? ' mobile-status-tab-active' : ''}`}
                onClick={() => setMobileStatus(status)}
              >
                {strings.statuses[status]}
                <span className="board-count">{groups[status].length}</span>
              </button>
            ))}
          </div>

          <div className="board">
            {taskStatuses.map((status) => (
              <BoardColumn
                key={status}
                status={status}
                tasks={groups[status]}
                user={user}
                weekStart={weekStart}
                onOpen={(task) => setOpenTask(task.id)}
                active={mobileStatus === status}
              />
            ))}
          </div>
        </DndContext>
      ) : null}

      {creating && teamId !== null ? (
        <Modal title={strings.newTask.title} onClose={() => setCreating(false)}>
          <NewTaskForm
            teamId={teamId}
            people={people.filter((person) => person.team_id === teamId)}
            onCreated={() => {
              setCreating(false)
              void loadTasks()
            }}
            onCancel={() => setCreating(false)}
          />
        </Modal>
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
              <label htmlFor="board-block-reason">{strings.board.blockedReason}</label>
              <input
                id="board-block-reason"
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
        <TaskDetailsPanel taskId={openTask} onClose={() => setOpenTask(null)} onChanged={() => void loadTasks()} />
      ) : null}
    </div>
  )
}
