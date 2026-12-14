import { DndContext, MouseSensor, useSensor, useSensors } from '@dnd-kit/core'
import type { DragEndEvent } from '@dnd-kit/core'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { PeopleResponse, Task, TaskResponse, TaskStatus, Team, TeamsResponse, User } from '../api/types'
import { useAuth } from '../auth/context'
import { AnnouncementsPanel } from '../components/AnnouncementsPanel'
import { BoardColumn } from '../components/BoardColumn'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { NewTaskForm } from '../components/NewTaskForm'
import { PageHeader } from '../components/Page'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { strings } from '../i18n/strings'
import { canCreateTask, canChangeStatus, groupByStatus, startOfWeek, taskStatuses, todayString } from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

const bucketLabels: Record<string, string> = {
  done: strings.buckets.done,
  in_progress: strings.buckets.in_progress,
  blocked: strings.buckets.blocked,
  overdue: strings.buckets.overdue,
}

export function TeamBoardPage() {
  const { user, meta } = useAuth()
  const [searchParams] = useSearchParams()
  const [teams, setTeams] = useState<Team[]>([])
  const [people, setPeople] = useState<User[]>([])
  const [tasks, setTasks] = useState<Task[]>([])
  const [teamId, setTeamId] = useState<number | null>(null)
  const [personId, setPersonId] = useState('')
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
  }, [teamId, personId, weekDate, bucket])

  useEffect(() => {
    void loadTasks()
  }, [loadTasks])

  const sensors = useSensors(useSensor(MouseSensor, { activationConstraint: { distance: 8 } }))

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

  const onDragEnd = (event: DragEndEvent) => {
    const taskId = Number(event.active.id)
    const to = event.over?.id as TaskStatus | undefined
    const task = tasks.find((t) => t.id === taskId)
    if (!task || !to || task.status === to) return
    if (!canChangeStatus(user, task, to)) return
    requestStatus(task, to)
  }

  const groups = groupByStatus(tasks)
  const weekStart = startOfWeek(weekDate, meta?.week_start ?? 'sunday')
  const canCreate = canCreateTask(user, teamId)
  const isReadOnly = user.role === 'viewer'

  return (
    <div className="page">
      <PageHeader
        title={strings.pages.board.title}
        subtitle={strings.pages.board.subtitle}
        actions={
          canCreate ? (
            <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
              <Icon name="plus" size={15} />
              {strings.board.newTask}
            </button>
          ) : undefined
        }
      />

      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      <div className="filter-bar card">
        {user.role === 'admin' || user.role === 'viewer' ? (
          <label className="filter-field">
            <span>{strings.board.filterTeam}</span>
            <select value={teamId ?? ''} onChange={(e) => setTeamId(e.target.value ? Number(e.target.value) : null)}>
              <option value="">{strings.board.allTeams}</option>
              {teams.map((team) => (
                <option key={team.id} value={team.id}>
                  {team.name}
                </option>
              ))}
            </select>
          </label>
        ) : null}
        <label className="filter-field">
          <span>{strings.board.filterPerson}</span>
          <select value={personId} onChange={(e) => setPersonId(e.target.value)}>
            <option value="">{strings.board.allPeople}</option>
            {people.map((person) => (
              <option key={person.id} value={person.id}>
                {person.display_name}
              </option>
            ))}
          </select>
        </label>
        <label className="filter-field">
          <span>{strings.board.filterWeek}</span>
          <input type="date" value={weekDate} onChange={(e) => setWeekDate(e.target.value)} />
        </label>
        <div className="filter-spacer" />
        {bucket && bucketLabels[bucket] ? (
          <span className="badge badge-info filter-chip">
            {bucketLabels[bucket]}
            <button type="button" className="filter-chip-clear" aria-label={strings.common.close} onClick={() => setBucket('')}>
              ×
            </button>
          </span>
        ) : null}
        {isReadOnly ? <span className="badge badge-neutral">{strings.board.readOnly}</span> : null}
      </div>

      {loading ? (
        <p className="muted">{strings.common.loading}</p>
      ) : (
        <DndContext sensors={sensors} onDragEnd={onDragEnd}>
          <div className="board">
            {taskStatuses.map((status) => (
              <BoardColumn
                key={status}
                status={status}
                tasks={groups[status]}
                user={user}
                weekStart={weekStart}
                onOpen={(task) => setOpenTask(task.id)}
                onStatus={requestStatus}
              />
            ))}
          </div>
        </DndContext>
      )}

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

      {user.role === 'lead' ? <AnnouncementsPanel /> : null}

      {openTask !== null ? (
        <TaskDetailsPanel
          taskId={openTask}
          onClose={() => setOpenTask(null)}
          onChanged={() => void loadTasks()}
        />
      ) : null}
    </div>
  )
}
