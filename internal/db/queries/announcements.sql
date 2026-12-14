-- name: CreateAnnouncement :one
INSERT INTO announcements (author_id, team_id, title, body, audience, created_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetAnnouncement :one
SELECT * FROM announcements WHERE id = ?;

-- name: ListAnnouncements :many
SELECT
    a.*,
    u.display_name AS author_name,
    t.name AS team_name,
    (SELECT COUNT(*) FROM announcement_reads ar WHERE ar.announcement_id = a.id) AS seen_by
FROM announcements a
JOIN users u ON u.id = a.author_id
LEFT JOIN teams t ON t.id = a.team_id
ORDER BY a.created_at DESC, a.id DESC;

-- name: MarkAnnouncementRead :exec
INSERT INTO announcement_reads (announcement_id, user_id, read_at)
VALUES (?, ?, ?)
ON CONFLICT(announcement_id, user_id) DO NOTHING;

-- name: ListAnnouncementReadsByUser :many
SELECT announcement_id FROM announcement_reads WHERE user_id = ?;
