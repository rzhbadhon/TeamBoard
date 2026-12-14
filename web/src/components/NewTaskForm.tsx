import { useState } from 'react'
import type { FormEvent } from 'react'

import { apiRequest } from '../api/client'
import type { TaskPriority, TaskResponse, User } from '../api/types'
import { strings } from '../i18n/strings'

interface NewTaskFormProps {
  teamId: number
  people: User[]
  onCreated: () => void
  onCancel: () => void
}

/** Create-task form used inside a modal on the team board. */
export function NewTaskForm({ teamId, people, onCreated, onCancel }: NewTaskFormProps) {
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [assigneeId, setAssigneeId] = useState(people.length > 0 ? String(people[0].id) : '')
  const [priority, setPriority] = useState<TaskPriority>('normal')
  const [dueDate, setDueDate] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!title.trim() || !assigneeId) {
      setError(strings.newTask.missing)
      return
    }
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TaskResponse>('/tasks', {
        method: 'POST',
        body: JSON.stringify({
          team_id: teamId,
          assignee_id: Number(assigneeId),
          title,
          description,
          priority,
          due_date: dueDate || null,
        }),
      })
      onCreated()
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="new-task-form" onSubmit={submit}>
      <div className="field">
        <label htmlFor="new-title">{strings.newTask.taskTitle}</label>
        <input id="new-title" value={title} onChange={(e) => setTitle(e.target.value)} autoFocus />
      </div>
      <div className="field">
        <label htmlFor="new-description">{strings.newTask.description}</label>
        <textarea
          id="new-description"
          rows={3}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </div>
      <div className="field-row">
        <div className="field">
          <label htmlFor="new-assignee">{strings.newTask.assignee}</label>
          <select id="new-assignee" value={assigneeId} onChange={(e) => setAssigneeId(e.target.value)}>
            {people.map((person) => (
              <option key={person.id} value={person.id}>
                {person.display_name}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor="new-priority">{strings.newTask.priority}</label>
          <select
            id="new-priority"
            value={priority}
            onChange={(e) => setPriority(e.target.value as TaskPriority)}
          >
            <option value="low">{strings.priorities.low}</option>
            <option value="normal">{strings.priorities.normal}</option>
            <option value="high">{strings.priorities.high}</option>
          </select>
        </div>
      </div>
      <div className="field">
        <label htmlFor="new-due">{strings.newTask.dueDate}</label>
        <input id="new-due" type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      <div className="form-actions">
        <button type="submit" className="button button-primary" disabled={busy}>
          {busy ? strings.newTask.creating : strings.newTask.create}
        </button>
        <button type="button" className="button button-ghost" onClick={onCancel} disabled={busy}>
          {strings.newTask.cancel}
        </button>
      </div>
    </form>
  )
}
