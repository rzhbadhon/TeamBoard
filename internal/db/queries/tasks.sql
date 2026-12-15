-- name: CreateTask :one
INSERT INTO tasks (
    team_id, assignee_id, created_by, title, description, priority, status,
    blocked_reason, due_date, week_start, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = ?;

-- name: GetTaskWithNames :one
SELECT
    t.*,
    assignee.display_name AS assignee_name,
    assignee.username AS assignee_username,
    creator.display_name AS creator_name,
    tm.name AS team_name,
    (SELECT COUNT(*) FROM comments c WHERE c.task_id = t.id) AS comments_count
FROM tasks t
JOIN users assignee ON assignee.id = t.assignee_id
JOIN users creator ON creator.id = t.created_by
JOIN teams tm ON tm.id = t.team_id
WHERE t.id = ?;

-- name: ListTasks :many
SELECT
    t.*,
    assignee.display_name AS assignee_name,
    tm.name AS team_name,
    (SELECT COUNT(*) FROM comments c WHERE c.task_id = t.id) AS comments_count
FROM tasks t
JOIN users assignee ON assignee.id = t.assignee_id
JOIN teams tm ON tm.id = t.team_id
WHERE (sqlc.narg('team_id') IS NULL OR t.team_id = sqlc.narg('team_id'))
  AND (sqlc.narg('assignee_id') IS NULL OR t.assignee_id = sqlc.narg('assignee_id'))
  AND (sqlc.narg('status') IS NULL OR t.status = sqlc.narg('status'))
  AND (
    sqlc.narg('week_start') IS NULL
    OR t.week_start = sqlc.narg('week_start')
    OR (t.status != 'done' AND t.week_start < sqlc.narg('week_start'))
  )
ORDER BY
    CASE t.priority WHEN 'high' THEN 0 WHEN 'normal' THEN 1 ELSE 2 END,
    t.id DESC;

-- name: UpdateTask :exec
UPDATE tasks
SET title = ?, description = ?, priority = ?, assignee_id = ?, due_date = ?,
    week_start = ?, updated_at = ?
WHERE id = ?;

-- name: UpdateTaskStatus :exec
UPDATE tasks
SET status = ?, blocked_reason = ?, done_at = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = ?;

-- name: CountTasks :one
SELECT COUNT(*) FROM tasks;
