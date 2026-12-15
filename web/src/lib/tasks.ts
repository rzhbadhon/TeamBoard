import type { Task, TaskStatus, User } from '../api/types'

export const taskStatuses: TaskStatus[] = ['todo', 'doing', 'blocked', 'review', 'done']

/** Client mirror of the server policy (server always has the last word). */
export function canEditTask(user: User, task: Task): boolean {
  if (user.role === 'admin') return true
  return user.role === 'lead' && user.team_id !== null && user.team_id === task.team_id
}

export function canCreateTask(user: User, teamId: number | null): boolean {
  if (user.role === 'admin') return true
  return user.role === 'lead' && teamId !== null && user.team_id === teamId
}

export function canChangeStatus(user: User, task: Task, to: TaskStatus): boolean {
  if (to === 'done') return false // done goes through approval
  if (task.status === 'done' && user.role === 'member') return false // reopening is for leads/admins
  switch (user.role) {
    case 'admin':
      return true
    case 'lead':
      return user.team_id !== null && user.team_id === task.team_id
    case 'member':
      return task.assignee_id === user.id
    default:
      return false
  }
}

export function canApprove(user: User, task: Task): boolean {
  if (task.status !== 'review') return false
  if (user.role === 'admin') return true
  return user.role === 'lead' && user.team_id !== null && user.team_id === task.team_id
}

export function canComment(user: User, task: Task): boolean {
  switch (user.role) {
    case 'admin':
    case 'viewer':
      return true
    case 'lead':
      return user.team_id !== null && user.team_id === task.team_id
    case 'member':
      return task.assignee_id === user.id
    default:
      return false
  }
}

export function canDeleteTask(user: User, task: Task): boolean {
  return canEditTask(user, task)
}

/** Statuses the user may move the task to right now (excluding done). */
export function nextStatuses(user: User, task: Task): TaskStatus[] {
  return taskStatuses.filter((s) => s !== task.status && s !== 'done' && canChangeStatus(user, task, s))
}

export function groupByStatus(tasks: Task[]): Record<TaskStatus, Task[]> {
  const groups: Record<TaskStatus, Task[]> = { todo: [], doing: [], blocked: [], review: [], done: [] }
  for (const task of tasks) {
    groups[task.status].push(task)
  }
  return groups
}

/** A task carries over when it is unfinished and from an earlier week. */
export function isCarriedOver(task: Task, weekStart: string): boolean {
  return task.week_start < weekStart && task.status !== 'done'
}

/** Local YYYY-MM-DD string (used to seed filters with today). */
export function todayString(now: Date = new Date()): string {
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

const dayNames = ['sunday', 'monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday']

/** Start (YYYY-MM-DD) of the week containing date, for a given week start day. */
export function startOfWeek(date: string, weekStart: string): string {
  const index = dayNames.indexOf(weekStart)
  if (index < 0) return date
  const d = new Date(`${date}T00:00:00`)
  if (Number.isNaN(d.getTime())) return date
  const delta = (d.getDay() - index + 7) % 7
  d.setDate(d.getDate() - delta)
  return todayString(d)
}

/** Human-friendly short date, e.g. "18 Dec 2026". */
export function formatDate(value: string | null): string {
  if (!value) return ''
  const date = new Date(`${value.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
}

/** Compact date for dense cards, e.g. "18 Dec". */
export function formatShortDate(value: string | null): string {
  if (!value) return ''
  const date = new Date(`${value.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

/** Human-readable file size. */
export function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} kB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

/** Human-friendly timestamp, e.g. "14 Dec 2026, 10:05". */
export function formatDateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/** The seven dates of the week that starts at weekStart. */
export function weekDays(weekStart: string): string[] {
  const start = new Date(`${weekStart}T00:00:00`)
  if (Number.isNaN(start.getTime())) return []
  const days: string[] = []
  for (let i = 0; i < 7; i += 1) {
    const day = new Date(start)
    day.setDate(start.getDate() + i)
    days.push(todayString(day))
  }
  return days
}

/** Short week label, e.g. "13–17 Dec". */
export function weekLabel(weekStart: string): string {
  const days = weekDays(weekStart)
  if (days.length === 0) return weekStart
  const first = new Date(`${days[0]}T00:00:00`)
  const last = new Date(`${days[6]}T00:00:00`)
  const month = last.toLocaleDateString('en-GB', { month: 'short' })
  return `${first.getDate()}–${last.getDate()} ${month}`
}

/** Week start dates around `current`, oldest first. */
export function weekOptions(current: string, back = 3, ahead = 1): string[] {
  const start = new Date(`${current}T00:00:00`)
  if (Number.isNaN(start.getTime())) return [current]
  const out: string[] = []
  for (let offset = -back; offset <= ahead; offset += 1) {
    const day = new Date(start)
    day.setDate(start.getDate() + offset * 7)
    out.push(todayString(day))
  }
  return out
}

/** Shifts a date by a number of days. */
export function shiftDate(date: string, days: number): string {
  const value = new Date(`${date}T00:00:00`)
  if (Number.isNaN(value.getTime())) return date
  value.setDate(value.getDate() + days)
  return todayString(value)
}
