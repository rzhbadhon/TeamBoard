import { describe, expect, it } from 'vitest'
import type { Role, Task, User } from '../api/types'
import {
  canApprove,
  canChangeStatus,
  canComment,
  canCreateTask,
  canEditTask,
  groupByStatus,
  isCarriedOver,
  nextStatuses,
  startOfWeek,
} from './tasks'

function user(role: Role, teamId: number | null = null, id = 1): User {
  return {
    id,
    username: 'user' + id,
    display_name: 'User ' + id,
    role,
    team_id: teamId,
    team_name: teamId ? 'Team' + teamId : '',
    must_change_password: false,
    disabled: false,
    created_at: '2026-01-01T00:00:00Z',
  }
}

function task(overrides: Partial<Task> = {}): Task {
  return {
    id: 1,
    team_id: 10,
    team_name: 'Development',
    assignee_id: 5,
    assignee_name: 'Member',
    created_by: 1,
    title: 'Task',
    description: '',
    priority: 'normal',
    status: 'todo',
    blocked_reason: '',
    due_date: null,
    week_start: '2026-12-13',
    created_at: '2026-12-13T10:00:00Z',
    updated_at: '2026-12-13T10:00:00Z',
    done_at: null,
    overdue: false,
    comments_count: 0,
    ...overrides,
  }
}

describe('canEditTask', () => {
  it('allows admins on any team and leads only on their team', () => {
    expect(canEditTask(user('admin'), task({ team_id: 99 }))).toBe(true)
    expect(canEditTask(user('lead', 10), task())).toBe(true)
    expect(canEditTask(user('lead', 11), task())).toBe(false)
  })
  it('forbids members and viewers', () => {
    expect(canEditTask(user('member', 10), task())).toBe(false)
    expect(canEditTask(user('viewer'), task())).toBe(false)
  })
})

describe('canCreateTask', () => {
  it('allows admins anywhere and leads on their own team', () => {
    expect(canCreateTask(user('admin'), null)).toBe(true)
    expect(canCreateTask(user('lead', 10), 10)).toBe(true)
    expect(canCreateTask(user('lead', 10), 11)).toBe(false)
    expect(canCreateTask(user('lead', 10), null)).toBe(false)
  })
  it('forbids members and viewers', () => {
    expect(canCreateTask(user('member', 10), 10)).toBe(false)
    expect(canCreateTask(user('viewer'), 10)).toBe(false)
  })
})

describe('canChangeStatus', () => {
  it('never allows moving to done (approval instead)', () => {
    expect(canChangeStatus(user('admin'), task(), 'done')).toBe(false)
    expect(canChangeStatus(user('lead', 10), task(), 'done')).toBe(false)
  })
  it('follows the matrix', () => {
    expect(canChangeStatus(user('admin'), task({ team_id: 99 }), 'doing')).toBe(true)
    expect(canChangeStatus(user('lead', 10), task(), 'doing')).toBe(true)
    expect(canChangeStatus(user('lead', 11), task(), 'doing')).toBe(false)
    expect(canChangeStatus(user('member', 10, 5), task(), 'review')).toBe(true)
    expect(canChangeStatus(user('member', 10, 6), task(), 'review')).toBe(false)
    expect(canChangeStatus(user('viewer'), task(), 'doing')).toBe(false)
  })
  it('lets only leads/admins reopen a done task', () => {
    const done = task({ status: 'done' })
    expect(canChangeStatus(user('member', 10, 5), done, 'doing')).toBe(false)
    expect(canChangeStatus(user('lead', 10), done, 'doing')).toBe(true)
    expect(canChangeStatus(user('admin'), done, 'doing')).toBe(true)
  })
})

describe('canApprove', () => {
  it('requires review status and lead/admin rights', () => {
    const review = task({ status: 'review' })
    expect(canApprove(user('lead', 10), review)).toBe(true)
    expect(canApprove(user('lead', 11), review)).toBe(false)
    expect(canApprove(user('admin'), review)).toBe(true)
    expect(canApprove(user('member', 10, 5), review)).toBe(false)
    expect(canApprove(user('viewer'), review)).toBe(false)
    expect(canApprove(user('lead', 10), task({ status: 'todo' }))).toBe(false)
  })
})

describe('canComment', () => {
  it('follows the matrix', () => {
    expect(canComment(user('admin'), task({ team_id: 99 }))).toBe(true)
    expect(canComment(user('viewer'), task({ team_id: 99 }))).toBe(true)
    expect(canComment(user('lead', 10), task())).toBe(true)
    expect(canComment(user('lead', 11), task())).toBe(false)
    expect(canComment(user('member', 10, 5), task())).toBe(true)
    expect(canComment(user('member', 10, 6), task())).toBe(false)
  })
})

describe('nextStatuses', () => {
  it('excludes done and the current status', () => {
    const next = nextStatuses(user('admin'), task())
    expect(next).not.toContain('done')
    expect(next).not.toContain('todo')
    expect(next).toContain('review')
  })
})

describe('groupByStatus', () => {
  it('groups tasks into all five columns', () => {
    const groups = groupByStatus([
      task({ id: 1, status: 'todo' }),
      task({ id: 2, status: 'doing' }),
      task({ id: 3, status: 'blocked' }),
      task({ id: 4, status: 'review' }),
      task({ id: 5, status: 'done' }),
    ])
    expect(Object.keys(groups)).toHaveLength(5)
    expect(groups.doing.map((t) => t.id)).toEqual([2])
    expect(groups.done.map((t) => t.id)).toEqual([5])
  })
})

describe('isCarriedOver', () => {
  it('is true for unfinished tasks from earlier weeks only', () => {
    expect(isCarriedOver(task({ week_start: '2026-12-06' }), '2026-12-13')).toBe(true)
    expect(isCarriedOver(task({ week_start: '2026-12-13' }), '2026-12-13')).toBe(false)
    expect(isCarriedOver(task({ week_start: '2026-12-06', status: 'done' }), '2026-12-13')).toBe(false)
  })
})

describe('startOfWeek', () => {
  it('snaps to the configured week start', () => {
    expect(startOfWeek('2026-12-14', 'sunday')).toBe('2026-12-13')
    expect(startOfWeek('2026-12-14', 'monday')).toBe('2026-12-14')
    expect(startOfWeek('2026-12-13', 'sunday')).toBe('2026-12-13')
    expect(startOfWeek('2026-01-01', 'sunday')).toBe('2025-12-28')
  })
  it('returns the input when the week start is unknown', () => {
    expect(startOfWeek('2026-12-14', 'funday')).toBe('2026-12-14')
  })
})
