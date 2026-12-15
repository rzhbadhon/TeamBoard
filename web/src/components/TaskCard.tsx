import { useDraggable } from '@dnd-kit/core'

import type { Task, User } from '../api/types'
import { strings } from '../i18n/strings'
import { canChangeStatus, formatShortDate, isCarriedOver, nextStatuses } from '../lib/tasks'
import { Icon } from './Icon'
import { Avatar } from './ui/Avatar'
import { PriorityChip } from './ui/Badge'

interface TaskCardProps {
  task: Task
  user: User
  weekStart: string
  onOpen: (task: Task) => void
}

/** A draggable board card: priority chip, title, blocker note, footer row. */
export function TaskCard({ task, user, weekStart, onOpen }: TaskCardProps) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({
    id: task.id,
    data: { taskId: task.id },
    disabled: nextStatuses(user, task).length === 0,
  })

  const style = transform ? { transform: `translate3d(${transform.x}px, ${transform.y}px, 0)` } : undefined
  const draggable = canChangeStatus(user, task, 'doing')

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`task-card${isDragging ? ' task-card-dragging' : ''}`}
      {...(draggable ? attributes : {})}
      {...(draggable ? listeners : {})}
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
        <PriorityChip priority={task.priority} />
        {isCarriedOver(task, weekStart) ? <span className="badge badge-small badge-neutral">{strings.board.carriedOver}</span> : null}
      </div>

      <h3 className="task-title">{task.title}</h3>

      {task.status === 'blocked' && task.blocked_reason ? (
        <p className="task-block-reason">{task.blocked_reason}</p>
      ) : null}

      <div className="task-footer">
        <Avatar name={task.assignee_name} size={24} />
        {task.due_date ? (
          <span className={`task-due${task.overdue ? ' task-due-overdue' : ''}`}>
            <Icon name="clock" size={13} />
            {formatShortDate(task.due_date)}
            {task.overdue ? <span className="visually-hidden"> · {strings.board.overdue}</span> : null}
          </span>
        ) : null}
        {task.comments_count > 0 ? (
          <span className="task-due" title={`${task.comments_count} ${strings.taskDetails.comments}`}>
            <Icon name="paperclip" size={13} />
            {task.comments_count}
          </span>
        ) : null}
      </div>
    </div>
  )
}
