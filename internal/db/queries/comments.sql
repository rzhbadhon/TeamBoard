-- name: CreateComment :one
INSERT INTO comments (task_id, author_id, body, created_at)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: ListCommentsByTask :many
SELECT c.*, u.display_name AS author_name
FROM comments c
JOIN users u ON u.id = c.author_id
WHERE c.task_id = ?
ORDER BY c.created_at ASC, c.id ASC;
