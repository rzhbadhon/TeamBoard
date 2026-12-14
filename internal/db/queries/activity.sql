-- name: CreateActivity :exec
INSERT INTO activity (task_id, actor_id, action, field, old_value, new_value, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: ListActivityByTask :many
SELECT a.*, u.display_name AS actor_name
FROM activity a
JOIN users u ON u.id = a.actor_id
WHERE a.task_id = ?
ORDER BY a.created_at ASC, a.id ASC;
