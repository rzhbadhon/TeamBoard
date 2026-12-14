import { useDraggable } from '@dnd-kit/core'

import type { Task, TaskStatus, User } from '../api/types'
import { strings } from '../i18n/strings'
import { canChangeStatus, formatDate, isCarriedOver, nextStatuses } from '../lib/tasks'

interface TaskCardProps {
  task: Task
  user: User
  weekStart: string
  onOpen: (task: Task) => void
  onStatus: (task: Task, to: TaskStatus) => void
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
        <span className="task-title">{task.title}</span>
        <span className={`badge badge-priority-${task.priority}`}>{strings.priorities[task.priority]}</span>
      </div>

      <div className="task-meta">
        <span>{task.assignee_name}</span>
        {task.due_date ? (
          <span className={task.overdue ? 'text-overdue' : ''}>
            {formatDate(task.due_date)}
            {task.overdue ? ` · ${strings.board.overdue}` : ''}
          </span>
        ) : null}
      </div>

      {task.status === 'blocked' && task.blocked_reason ? (
        <p className="task-block-reason">{task.blocked_reason}</p>
      ) : null}

      {isCarriedOver(task, weekStart) ? (
        <span className="badge badge-warning">{strings.board.carriedOver}</span>
      ) : null}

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
