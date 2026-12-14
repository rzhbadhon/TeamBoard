-- name: CreateNotification :one
INSERT INTO notifications (user_id, type, title, body, link, created_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListNotificationsByUser :many
SELECT * FROM notifications
WHERE user_id = ?
ORDER BY created_at DESC, id DESC
LIMIT 50;

-- name: GetNotification :one
SELECT * FROM notifications WHERE id = ? AND user_id = ?;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notifications WHERE user_id = ? AND read_at IS NULL;

-- name: MarkNotificationRead :exec
UPDATE notifications SET read_at = ?
WHERE id = ? AND user_id = ?;

-- name: MarkAllNotificationsRead :exec
UPDATE notifications SET read_at = ?
WHERE user_id = ? AND read_at IS NULL;
