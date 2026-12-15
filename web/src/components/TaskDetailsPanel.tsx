import { useCallback, useEffect, useRef, useState } from 'react'
import type { DragEvent, FormEvent } from 'react'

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
import { Icon } from './Icon'
import { Avatar } from './ui/Avatar'
import { PriorityChip, StatusChip } from './ui/Badge'
import { Button } from './ui/Button'
import { Drawer } from './ui/Drawer'
import { ErrorLine, LoadingLine } from './ui/EmptyState'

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

/** Right-hand task drawer: fields, status pills, uploads, comments, history. */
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
  const [dropActive, setDropActive] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)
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

  const uploadFile = async () => {
    if (!task || !selectedFile) return
    setUploading(true)
    setError(null)
    try {
      const body = new FormData()
      body.append('file', selectedFile)
      const csrf = getCsrfToken()
      const response = await fetch(`/api/v1/tasks/${task.id}/attachments`, {
        method: 'POST',
        headers: csrf ? { 'X-CSRF-Token': csrf } : undefined,
        body,
      })
      if (!response.ok) {
        const parsed = parseErrorBody(await response.text())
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
      setError(message(err))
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

  const onDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    setDropActive(false)
    const file = event.dataTransfer.files?.[0]
    if (file) setSelectedFile(file)
  }

  const teamPeople = task ? people.filter((person) => person.team_id === task.team_id) : []
  const movable = task ? nextStatuses(user, task) : []

  return (
    <Drawer title={strings.taskDetails.title} onClose={onClose}>
      {loading ? <LoadingLine /> : null}
      {error ? <ErrorLine message={error} /> : null}

      {task ? (
        <>
          {editing ? (
            <form className="drawer-section" onSubmit={saveEdit}>
              <div className="field">
                <label htmlFor="edit-title">{strings.newTask.taskTitle}</label>
                <input id="edit-title" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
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
                <Button type="submit" variant="primary" disabled={busy}>
                  {busy ? strings.taskDetails.saving : strings.taskDetails.save}
                </Button>
                <Button variant="ghost" onClick={() => setEditing(false)} disabled={busy}>
                  {strings.common.cancel}
                </Button>
              </div>
            </form>
          ) : (
            <>
              <div className="drawer-section">
                <div className="drawer-task-meta">
                  <PriorityChip priority={task.priority} />
                  <StatusChip status={task.status} overdue={task.overdue} />
                  {task.overdue ? (
                    <span className="badge badge-small badge-tone-red">{strings.board.overdue}</span>
                  ) : null}
                </div>
                <h2 className="drawer-task-title">{task.title}</h2>
                <p className="drawer-description">{task.description || strings.taskDetails.noDescription}</p>
                <div className="form-actions">
                  {canEditTask(user, task) ? (
                    <Button size="sm" variant="secondary" icon={<Icon name="edit" size={14} />} onClick={startEditing} disabled={busy}>
                      {strings.taskDetails.edit}
                    </Button>
                  ) : null}
                  {canApprove(user, task) ? (
                    <Button size="sm" variant="primary" onClick={() => void approve()} disabled={busy}>
                      {strings.taskDetails.approve}
                    </Button>
                  ) : null}
                  {canDeleteTask(user, task) ? (
                    <Button size="sm" variant="danger" icon={<Icon name="trash" size={14} />} onClick={() => void remove()} disabled={busy}>
                      {strings.taskDetails.delete}
                    </Button>
                  ) : null}
                </div>
              </div>

              <div className="inner-panel">
                <dl className="meta-grid">
                  <div>
                    <dt>{strings.taskDetails.assignee}</dt>
                    <dd className="cell-person">
                      <Avatar name={task.assignee_name} size={24} />
                      {task.assignee_name}
                    </dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.status}</dt>
                    <dd>
                      <StatusChip status={task.status} />
                    </dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.team}</dt>
                    <dd>{task.team_name}</dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.dueDate}</dt>
                    <dd className={task.overdue ? 'task-due-overdue' : ''}>
                      {task.due_date ? formatDate(task.due_date) : '–'}
                    </dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.week}</dt>
                    <dd>{formatDate(task.week_start)}</dd>
                  </div>
                  <div>
                    <dt>{strings.taskDetails.priority}</dt>
                    <dd>{strings.priorities[task.priority]}</dd>
                  </div>
                </dl>
              </div>

              {task.status === 'blocked' && task.blocked_reason ? (
                <p className="notice notice-warning">
                  <strong>{strings.taskDetails.blockedReason}:</strong> {task.blocked_reason}
                </p>
              ) : null}

              {movable.length > 0 ? (
                <div className="drawer-section">
                  <span className="field-label">{strings.taskDetails.moveTo}</span>
                  <div className="segmented" role="group" aria-label={strings.taskDetails.moveTo}>
                    {movable.map((status) => (
                      <button
                        key={status}
                        type="button"
                        className="segmented-button"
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
                        <Button type="submit" variant="primary" size="sm" disabled={busy || !blockReason.trim()}>
                          {strings.board.confirmBlock}
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => setPendingBlock(false)}>
                          {strings.common.cancel}
                        </Button>
                      </div>
                    </form>
                  ) : null}
                </div>
              ) : null}
            </>
          )}

          <section className="drawer-section">
            <h3 className="drawer-section-title">{strings.attachments.title}</h3>
            {details && details.attachments.length > 0 ? (
              <div>
                {details.attachments.map((attachment) => (
                  <div key={attachment.id} className="attachment-row">
                    <div className="list-row-text">
                      <a
                        className="attachment-name link-button"
                        href={`/api/v1/attachments/${attachment.id}/download`}
                        download={attachment.original_name}
                      >
                        {attachment.original_name}
                      </a>
                      <span className="attachment-meta">
                        {formatSize(attachment.size_bytes)} · {attachment.uploader_name} ·{' '}
                        {formatDateTime(attachment.created_at)}
                      </span>
                    </div>
                    <Button size="sm" variant="ghost" onClick={() => void deleteAttachment(attachment)}>
                      {strings.attachments.delete}
                    </Button>
                  </div>
                ))}
              </div>
            ) : (
              <p className="muted">{strings.attachments.empty}</p>
            )}

            {canComment(user, task) ? (
              <div className="drawer-section">
                <div
                  className={`drop-zone${dropActive ? ' drop-zone-active' : ''}`}
                  role="button"
                  tabIndex={0}
                  onClick={() => fileInputRef.current?.click()}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' || event.key === ' ') {
                      event.preventDefault()
                      fileInputRef.current?.click()
                    }
                  }}
                  onDragOver={(event) => {
                    event.preventDefault()
                    setDropActive(true)
                  }}
                  onDragLeave={() => setDropActive(false)}
                  onDrop={onDrop}
                >
                  <span className="drop-zone-icon" aria-hidden="true">
                    <Icon name="upload" size={16} />
                  </span>
                  {selectedFile ? selectedFile.name : strings.attachments.dropHint}
                  <span className="field-hint">{strings.attachments.allowed}</span>
                  <input
                    ref={fileInputRef}
                    type="file"
                    aria-label={strings.attachments.upload}
                    accept=".png,.jpg,.jpeg,.gif,.webp,.pdf,.txt,.md,.csv,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.odt,.ods,.odp"
                    onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)}
                  />
                </div>
                <div className="form-actions">
                  <Button
                    variant="primary"
                    size="sm"
                    disabled={uploading || !selectedFile}
                    onClick={() => void uploadFile()}
                  >
                    {uploading ? strings.attachments.uploading : strings.attachments.upload}
                  </Button>
                </div>
              </div>
            ) : null}
          </section>

          <section className="drawer-section">
            <h3 className="drawer-section-title">{strings.taskDetails.comments}</h3>
            {details && details.comments.length > 0 ? (
              <div className="comment-thread">
                {details.comments.map((comment) => (
                  <div key={comment.id} className="comment">
                    <Avatar name={comment.author_name} size={32} />
                    <div className="comment-bubble">
                      <span className="comment-author">{comment.author_name}</span>{' '}
                      <span className="comment-time">{formatDateTime(comment.created_at)}</span>
                      <p className="comment-body">{comment.body}</p>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <p className="muted">{strings.taskDetails.noComments}</p>
            )}
            {canComment(user, task) ? (
              <form className="comment-thread" onSubmit={addComment}>
                <div className="field">
                  <label htmlFor="comment-body" className="visually-hidden">
                    {strings.taskDetails.commentPlaceholder}
                  </label>
                  <textarea
                    id="comment-body"
                    rows={2}
                    value={commentBody}
                    placeholder={strings.taskDetails.commentPlaceholder}
                    onChange={(e) => setCommentBody(e.target.value)}
                  />
                </div>
                <div className="form-actions">
                  <Button type="submit" variant="primary" size="sm" disabled={busy || !commentBody.trim()}>
                    {busy ? strings.taskDetails.posting : strings.taskDetails.addComment}
                  </Button>
                </div>
              </form>
            ) : null}
          </section>

          <section className="drawer-section">
            <h3 className="drawer-section-title">{strings.taskDetails.activity}</h3>
            {details && details.activity.length > 0 ? (
              <div className="timeline">
                {details.activity.map((entry) => (
                  <div className="timeline-item" key={entry.id}>
                    <span className="timeline-dot" aria-hidden="true" />
                    <div>
                      <p className="timeline-text">
                        <strong>{entry.actor_name}</strong> {activityLine(entry)}
                      </p>
                      <span className="timeline-time">{formatDateTime(entry.created_at)}</span>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <p className="muted">{strings.taskDetails.noActivity}</p>
            )}
          </section>
        </>
      ) : null}
    </Drawer>
  )
}
