-- name: CreateUser :one
INSERT INTO users (
    username, display_name, password_hash, role, team_id,
    must_change_password, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY username;

-- name: ListUsersWithTeam :many
SELECT u.*, t.name AS team_name
FROM users u
LEFT JOIN teams t ON t.id = u.team_id
ORDER BY u.username;

-- name: GetUserWithTeam :one
SELECT u.*, t.name AS team_name
FROM users u
LEFT JOIN teams t ON t.id = u.team_id
WHERE u.id = ?;

-- name: UpdateUser :exec
UPDATE users
SET display_name = ?, role = ?, team_id = ?, updated_at = ?
WHERE id = ?;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = ?, must_change_password = ?, updated_at = ?
WHERE id = ?;

-- name: SetUserDisabled :exec
UPDATE users
SET disabled_at = ?, updated_at = ?
WHERE id = ?;

-- name: CountEnabledAdmins :one
SELECT COUNT(*) FROM users WHERE role = 'admin' AND disabled_at IS NULL;
