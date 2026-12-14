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
  onStatus: (task: Task, to: TaskStatus) => void
}

/** One droppable board column. */
export function BoardColumn({ status, tasks, user, weekStart, onOpen, onStatus }: BoardColumnProps) {
  const { setNodeRef, isOver } = useDroppable({ id: status })

  return (
    <section ref={setNodeRef} className={`board-column${isOver ? ' board-column-over' : ''}`} aria-label={strings.statuses[status]}>
      <header className="board-column-header">
        <h2>{strings.statuses[status]}</h2>
        <span className="badge badge-neutral">{tasks.length}</span>
      </header>
      <div className="board-column-body">
        {tasks.length === 0 ? <p className="board-empty">{strings.board.noTasks}</p> : null}
        {tasks.map((task) => (
          <TaskCard
            key={task.id}
            task={task}
            user={user}
            weekStart={weekStart}
            onOpen={onOpen}
            onStatus={onStatus}
          />
        ))}
      </div>
    </section>
  )
}
