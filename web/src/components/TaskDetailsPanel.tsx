import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { apiRequest, getCsrfToken } from '../api/client'
import type {
  Attachment,
  PeopleResponse,
  TaskActivity,
  TaskComment,
  TaskDetails,
  TaskPriority,
  TaskResponse,
  TaskStatus,
  User,
} from '../api/types'
import { useAuth } from '../auth/context'
import { strings } from '../i18n/strings'
import { parseErrorBody } from '../lib/errors'
import {
  canApprove,
  canComment,
  canDeleteTask,
  canEditTask,
  formatDate,
  formatDateTime,
  formatSize,
  nextStatuses,
  taskStatuses,
} from '../lib/tasks'
import { Icon } from '../components/Icon'

interface TaskDetailsPanelProps {
  taskId: number
  onClose: () => void
  onChanged: () => void
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

function statusLabel(value: string): string {
  const status = taskStatuses.find((s) => s === value)
  return status ? strings.statuses[status] : value
}

function activityLine(entry: TaskActivity): string {
  switch (entry.action) {
    case 'created':
      return strings.activity.created
    case 'assigned':
      return `${strings.activity.assigned}: ${entry.old_value || '–'} → ${entry.new_value || '–'}`
    case 'status':
      if (entry.field === 'blocked_reason') {
        return `${strings.board.blockedReason}: ${entry.old_value || '–'} → ${entry.new_value || '–'}`
      }
      return `${strings.activity.status}: ${statusLabel(entry.old_value)} → ${statusLabel(entry.new_value)}`
    default:
      return entry.field ? `${strings.activity.updated} ${entry.field}` : strings.activity.updated
  }
}

/** Right-hand drawer with a task's fields, comments and history. */
export function TaskDetailsPanel({ taskId, onClose, onChanged }: TaskDetailsPanelProps) {
  const { user } = useAuth()
  const [details, setDetails] = useState<TaskDetails | null>(null)
  const [people, setPeople] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(false)
  const [form, setForm] = useState({
    title: '',
    description: '',
    priority: 'normal' as TaskPriority,
    assigneeId: '',
    dueDate: '',
  })
  const [commentBody, setCommentBody] = useState('')
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [uploading, setUploading] = useState(false)
  const [pendingBlock, setPendingBlock] = useState(false)
  const [blockReason, setBlockReason] = useState('')

  const load = useCallback(async () => {
    try {
      const [taskDetails, peopleRes] = await Promise.all([
        apiRequest<TaskDetails>(`/tasks/${taskId}`),
        apiRequest<PeopleResponse>('/people'),
      ])
      setDetails(taskDetails)
      setPeople(peopleRes.people)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [taskId])

  useEffect(() => {
    setLoading(true)
    setEditing(false)
    setError(null)
    void load()
  }, [load])

  if (!user) return null
  const task = details?.task ?? null

  const moveTo = async (to: TaskStatus, reason = '') => {
    if (!task) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TaskResponse>(`/tasks/${task.id}/status`, {
        method: 'POST',
        body: JSON.stringify({ status: to, blocked_reason: reason }),
      })
      setPendingBlock(false)
      setBlockReason('')
      await load()
      onChanged()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const approve = async () => {
    if (!task) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TaskResponse>(`/tasks/${task.id}/approve`, { method: 'POST' })
      await load()
      onChanged()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const startEditing = () => {
    if (!task) return
    setForm({
      title: task.title,
      description: task.description,
      priority: task.priority,
      assigneeId: String(task.assignee_id),
      dueDate: task.due_date ?? '',
    })
    setError(null)
    setEditing(true)
  }

  const saveEdit = async (event: FormEvent) => {
    event.preventDefault()
    if (!task) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<TaskResponse>(`/tasks/${task.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          title: form.title,
          description: form.description,
          priority: form.priority,
          assignee_id: Number(form.assigneeId),
          due_date: form.dueDate || null,
        }),
      })
      setEditing(false)
      await load()
      onChanged()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const uploadFile = async (event: FormEvent) => {
    event.preventDefault()
    if (!task || !selectedFile) return
    setUploading(true)
    setError(null)
    try {
      const form = new FormData()
      form.append('file', selectedFile)
      // apiRequest sets JSON headers, so uploads use fetch directly.
      const csrf = getCsrfToken()
      const response = await fetch(`/api/v1/tasks/${task.id}/attachments`, {
        method: 'POST',
        headers: csrf ? { 'X-CSRF-Token': csrf } : undefined,
        body: form,
      })
      if (!response.ok) {
        const body = await response.text()
        const parsed = parseErrorBody(body)
        throw new Error(parsed.message)
      }
      setSelectedFile(null)
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.attachments.uploadFailed)
    } finally {
      setUploading(false)
    }
  }

  const deleteAttachment = async (attachment: Attachment) => {
    if (!window.confirm(strings.attachments.deleteConfirm)) return
    setError(null)
    try {
      await apiRequest<void>(`/attachments/${attachment.id}`, { method: 'DELETE' })
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : strings.common.genericError)
    }
  }

  const remove = async () => {
    if (!task) return
    if (!window.confirm(strings.taskDetails.deleteConfirm)) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<void>(`/tasks/${task.id}`, { method: 'DELETE' })
      onChanged()
      onClose()
    } catch (err) {
      setError(message(err))
      setBusy(false)
    }
  }

  const addComment = async (event: FormEvent) => {
    event.preventDefault()
    if (!task) return
    setBusy(true)
    setError(null)
    try {
      await apiRequest<{ comment: TaskComment }>(`/tasks/${task.id}/comments`, {
        method: 'POST',
        body: JSON.stringify({ body: commentBody }),
      })
      setCommentBody('')
      await load()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const teamPeople = task ? people.filter((person) => person.team_id === task.team_id) : []
  const movable = task ? nextStatuses(user, task) : []

  return (
    <div className="drawer-backdrop" role="presentation" onMouseDown={onClose}>
      <aside
        className="drawer"
        role="dialog"
        aria-modal="true"
        aria-label={strings.taskDetails.title}
        onMouseDown={(event) => event.stopPropagation()}
      >
        <header className="drawer-header">
          <h2>{strings.taskDetails.title}</h2>
          <button type="button" className="icon-button" onClick={onClose} aria-label={strings.common.close}>
            <Icon name="close" size={18} />
          </button>
        </header>

        {loading ? <p className="muted">{strings.taskDetails.loading}</p> : null}
        {error ? (
          <p className="form-error" role="alert">
            {error}
          </p>
        ) : null}

        {task ? (
          <>
            {editing ? (
              <form className="edit-form" onSubmit={saveEdit}>
                <div className="field">
                  <label htmlFor="edit-title">{strings.newTask.taskTitle}</label>
                  <input
                    id="edit-title"
                    value={form.title}
                    onChange={(e) => setForm({ ...form, title: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label htmlFor="edit-description">{strings.newTask.description}</label>
                  <textarea
                    id="edit-description"
                    rows={4}
                    value={form.description}
                    onChange={(e) => setForm({ ...form, description: e.target.value })}
                  />
                </div>
                <div className="field-row">
                  <div className="field">
                    <label htmlFor="edit-priority">{strings.newTask.priority}</label>
                    <select
                      id="edit-priority"
                      value={form.priority}
                      onChange={(e) => setForm({ ...form, priority: e.target.value as TaskPriority })}
                    >
                      <option value="low">{strings.priorities.low}</option>
                      <option value="normal">{strings.priorities.normal}</option>
                      <option value="high">{strings.priorities.high}</option>
                    </select>
                  </div>
                  <div className="field">
                    <label htmlFor="edit-due">{strings.newTask.dueDate}</label>
                    <input
                      id="edit-due"
                      type="date"
                      value={form.dueDate}
                      onChange={(e) => setForm({ ...form, dueDate: e.target.value })}
                    />
                  </div>
                </div>
                <div className="field">
                  <label htmlFor="edit-assignee">{strings.newTask.assignee}</label>
                  <select
                    id="edit-assignee"
                    value={form.assigneeId}
                    onChange={(e) => setForm({ ...form, assigneeId: e.target.value })}
                  >
                    {teamPeople.map((person) => (
                      <option key={person.id} value={person.id}>
                        {person.display_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="form-actions">
                  <button type="submit" className="button button-primary" disabled={busy}>
                    {busy ? strings.taskDetails.saving : strings.taskDetails.save}
                  </button>
                  <button type="button" className="button button-ghost" onClick={() => setEditing(false)} disabled={busy}>
                    {strings.common.cancel}
                  </button>
                </div>
              </form>
            ) : (
              <>
                <div className="drawer-title-row">
                  <h3 className="drawer-task-title">{task.title}</h3>
                  <span className={`badge badge-priority-${task.priority}`}>
                    {strings.priorities[task.priority]}
                  </span>
                </div>
                <p className="task-description">{task.description || strings.taskDetails.noDescription}</p>

                <dl className="meta-grid">
                  <div>
                    <dt>{strings.taskDetails.assignee}</dt>
                    <dd>{task.assignee_name}</dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.status}</dt>
                    <dd>
                      <span className={`badge badge-status-${task.status}`}>{strings.statuses[task.status]}</span>
                    </dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.team}</dt>
                    <dd>{task.team_name}</dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.dueDate}</dt>
                    <dd className={task.overdue ? 'text-overdue' : ''}>
                      {task.due_date ? formatDate(task.due_date) : '–'}
                      {task.overdue ? ` · ${strings.board.overdue}` : ''}
                    </dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.week}</dt>
                    <dd>{formatDate(task.week_start)}</dd>
                  </div>
                </dl>

                {task.status === 'blocked' && task.blocked_reason ? (
                  <p className="notice notice-warning">
                    <strong>{strings.taskDetails.blockedReason}:</strong> {task.blocked_reason}
                  </p>
                ) : null}

                <div className="drawer-actions">
                  {canEditTask(user, task) ? (
                    <button type="button" className="button button-small button-ghost" onClick={startEditing} disabled={busy}>
                      {strings.taskDetails.edit}
                    </button>
                  ) : null}
                  {canApprove(user, task) ? (
                    <button type="button" className="button button-small button-primary" onClick={() => void approve()} disabled={busy}>
                      {strings.taskDetails.approve}
                    </button>
                  ) : null}
                  {canDeleteTask(user, task) ? (
                    <button type="button" className="button button-small button-danger-ghost" onClick={() => void remove()} disabled={busy}>
                      {strings.taskDetails.delete}
                    </button>
                  ) : null}
                </div>

                {movable.length > 0 ? (
                  <div className="status-actions" aria-label={strings.taskDetails.moveTo}>
                    <span className="status-actions-label">{strings.taskDetails.moveTo}:</span>
                    {movable.map((status) => (
                      <button
                        key={status}
                        type="button"
                        className="button button-small button-ghost"
                        disabled={busy}
                        onClick={() => {
                          if (status === 'blocked') {
                            setPendingBlock(true)
                            setBlockReason('')
                          } else {
                            void moveTo(status)
                          }
                        }}
                      >
                        {strings.statuses[status]}
                      </button>
                    ))}
                  </div>
                ) : null}

                {pendingBlock ? (
                  <form
                    className="block-form"
                    onSubmit={(event) => {
                      event.preventDefault()
                      void moveTo('blocked', blockReason)
                    }}
                  >
                    <div className="field">
                      <label htmlFor="block-reason">{strings.board.blockedReason}</label>
                      <input
                        id="block-reason"
                        value={blockReason}
                        placeholder={strings.board.reasonPlaceholder}
                        onChange={(e) => setBlockReason(e.target.value)}
                        autoFocus
                      />
                    </div>
                    <div className="form-actions">
                      <button type="submit" className="button button-primary button-small" disabled={busy || !blockReason.trim()}>
                        {strings.board.confirmBlock}
                      </button>
                      <button type="button" className="button button-small button-ghost" onClick={() => setPendingBlock(false)}>
                        {strings.common.cancel}
                      </button>
                    </div>
                  </form>
                ) : null}
              </>
            )}

            <section className="drawer-section">
              <h3>{strings.attachments.title}</h3>
              {details && details.attachments.length > 0 ? (
                <ul className="attachment-list">
                  {details.attachments.map((attachment) => (
                    <li key={attachment.id} className="attachment-item">
                      <div>
                        <a
                          className="link-button"
                          href={`/api/v1/attachments/${attachment.id}/download`}
                          download={attachment.original_name}
                        >
                          {attachment.original_name}
                        </a>
                        <div className="task-meta">
                          <span>{formatSize(attachment.size_bytes)}</span>
                          <span>{attachment.uploader_name}</span>
                          <span className="muted small">{formatDateTime(attachment.created_at)}</span>
                        </div>
                      </div>
                      <button
                        type="button"
                        className="button button-small button-danger-ghost"
                        onClick={() => void deleteAttachment(attachment)}
                      >
                        {strings.attachments.delete}
                      </button>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="muted">{strings.attachments.empty}</p>
              )}
              {canComment(user, task) ? (
                <form className="attachment-form" onSubmit={uploadFile}>
                  <input
                    type="file"
                    aria-label={strings.attachments.upload}
                    accept=".png,.jpg,.jpeg,.gif,.webp,.pdf,.txt,.md,.csv,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.odt,.ods,.odp"
                    onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)}
                  />
                  <span className="field-hint">{strings.attachments.allowed}</span>
                  <button type="submit" className="button button-small button-primary" disabled={uploading || !selectedFile}>
                    {uploading ? strings.attachments.uploading : strings.attachments.upload}
                  </button>
                </form>
              ) : null}
            </section>

            <section className="drawer-section">
              <h3>{strings.taskDetails.comments}</h3>
              {details && details.comments.length > 0 ? (
                <ul className="comment-list">
                  {details.comments.map((comment) => (
                    <li key={comment.id} className="comment">
                      <div className="comment-header">
                        <strong>{comment.author_name}</strong>
                        <span className="muted">{formatDateTime(comment.created_at)}</span>
                      </div>
                      <p>{comment.body}</p>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="muted">{strings.taskDetails.noComments}</p>
              )}
              {canComment(user, task) ? (
                <form className="comment-form" onSubmit={addComment}>
                  <textarea
                    rows={2}
                    value={commentBody}
                    placeholder={strings.taskDetails.commentPlaceholder}
                    aria-label={strings.taskDetails.commentPlaceholder}
                    onChange={(e) => setCommentBody(e.target.value)}
                  />
                  <button type="submit" className="button button-small button-primary" disabled={busy || !commentBody.trim()}>
                    {busy ? strings.taskDetails.posting : strings.taskDetails.addComment}
                  </button>
                </form>
              ) : null}
            </section>

            <section className="drawer-section">
              <h3>{strings.taskDetails.activity}</h3>
              {details && details.activity.length > 0 ? (
                <ul className="activity-list">
                  {details.activity.map((entry) => (
                    <li key={entry.id}>
                      <span className="activity-dot" aria-hidden="true" />
                      <div>
                        <p>
                          <strong>{entry.actor_name}</strong> {activityLine(entry)}
                        </p>
                        <span className="muted small">{formatDateTime(entry.created_at)}</span>
                      </div>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="muted">{strings.taskDetails.noActivity}</p>
              )}
            </section>
          </>
        ) : null}
      </aside>
    </div>
  )
}
