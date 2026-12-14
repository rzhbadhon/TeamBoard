import { useDraggable } from '@dnd-kit/core'

import type { Task, TaskStatus, User } from '../api/types'
import { strings } from '../i18n/strings'
import { canChangeStatus, formatShortDate, isCarriedOver, nextStatuses } from '../lib/tasks'
import { Icon } from './Icon'

interface TaskCardProps {
  task: Task
  user: User
  weekStart: string
  onOpen: (task: Task) => void
  onStatus: (task: Task, to: TaskStatus) => void
}

function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .map((part) => part[0])
    .slice(0, 2)
    .join('')
    .toUpperCase() || '?'
}

/** A draggable board card. The mobile select replaces drag-and-drop. */
export function TaskCard({ task, user, weekStart, onOpen, onStatus }: TaskCardProps) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({
    id: task.id,
    data: { taskId: task.id },
    disabled: !nextStatuses(user, task).length,
  })

  const style = transform
    ? { transform: `translate3d(${transform.x}px, ${transform.y}px, 0)` }
    : undefined
  const movable = nextStatuses(user, task)

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`task-card${isDragging ? ' task-card-dragging' : ''}`}
      {...attributes}
      {...listeners}
      onClick={() => onOpen(task)}
      role="button"
      tabIndex={0}
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          onOpen(task)
        }
      }}
    >
      <div className="task-card-top">
        <span className={`task-priority task-priority-${task.priority}`}>
          <span className="task-priority-dot" aria-hidden="true" />
          {strings.priorities[task.priority]}
        </span>
        {isCarriedOver(task, weekStart) ? (
          <span className="task-flag">{strings.board.carriedOver}</span>
        ) : null}
      </div>

      <h3 className="task-title">{task.title}</h3>

      {task.status === 'blocked' && task.blocked_reason ? (
        <p className="task-block-reason">{task.blocked_reason}</p>
      ) : null}

      <div className="task-footer">
        <span className="avatar avatar-sm" aria-hidden="true">
          {initials(task.assignee_name)}
        </span>
        <span className="task-assignee" title={task.assignee_name}>
          {task.assignee_name.split(/\s+/).filter(Boolean)[0] ?? task.assignee_name}
        </span>
        {task.due_date ? (
          <span
            className={`task-due${task.overdue ? ' task-due-overdue' : ''}`}
            title={task.overdue ? strings.board.overdue : undefined}
          >
            <Icon name="clock" size={11} />
            {formatShortDate(task.due_date)}
            {task.overdue ? <span className="visually-hidden"> · {strings.board.overdue}</span> : null}
          </span>
        ) : null}
      </div>

      {movable.length > 0 ? (
        <select
          className="card-move"
          aria-label={strings.board.mobileMove}
          value=""
          onClick={(event) => event.stopPropagation()}
          onChange={(event) => {
            const to = event.target.value as TaskStatus
            if (to && canChangeStatus(user, task, to)) onStatus(task, to)
            event.target.value = ''
          }}
        >
          <option value="">{strings.board.mobileMove}</option>
          {movable.map((status) => (
            <option key={status} value={status}>
              {strings.statuses[status]}
            </option>
          ))}
        </select>
      ) : null}
    </div>
  )
}
