-- name: CreateAttachment :one
INSERT INTO attachments (task_id, uploader_id, stored_name, original_name, content_type, size_bytes, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetAttachment :one
SELECT * FROM attachments WHERE id = ?;

-- name: ListAttachmentsByTask :many
SELECT a.*, u.display_name AS uploader_name
FROM attachments a
JOIN users u ON u.id = a.uploader_id
WHERE a.task_id = ?
ORDER BY a.created_at ASC, a.id ASC;

-- name: DeleteAttachment :exec
DELETE FROM attachments WHERE id = ?;
