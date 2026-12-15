import { useDroppable } from '@dnd-kit/core'

import type { Task, TaskStatus, User } from '../api/types'
import { strings } from '../i18n/strings'
import { TaskCard } from './TaskCard'

interface BoardColumnProps {
  status: TaskStatus
  tasks: Task[]
  user: User
  weekStart: string
  onOpen: (task: Task) => void
  /** Mobile shows one column at a time. */
  active?: boolean
}

/** One droppable board column on a `--surface-2` panel. */
export function BoardColumn({ status, tasks, user, weekStart, onOpen, active = false }: BoardColumnProps) {
  const { setNodeRef, isOver } = useDroppable({ id: status })

  return (
    <section
      ref={setNodeRef}
      className={`board-column${isOver ? ' board-column-over' : ''}${active ? ' board-column-mobile-active' : ''}`}
      data-status={status}
      aria-label={strings.statuses[status]}
    >
      <header className="board-column-header">
        <h2 className="board-column-title">
          <span className={`column-dot column-dot-${status}`} aria-hidden="true" />
          {strings.statuses[status]}
        </h2>
        <span className="board-count" aria-label={`${tasks.length} ${strings.board.taskCount}`}>
          {tasks.length}
        </span>
      </header>
      <div className="board-column-body">
        {tasks.length === 0 ? <p className="board-empty">{strings.board.noTasks}</p> : null}
        {tasks.map((task) => (
          <TaskCard key={task.id} task={task} user={user} weekStart={weekStart} onOpen={onOpen} />
        ))}
      </div>
    </section>
  )
}
