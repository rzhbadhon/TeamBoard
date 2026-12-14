-- name: CreateTeam :one
INSERT INTO teams (name, created_at, updated_at)
VALUES (?, ?, ?)
RETURNING *;

-- name: GetTeam :one
SELECT * FROM teams WHERE id = ?;

-- name: GetTeamByName :one
SELECT * FROM teams WHERE name = ?;

-- name: ListTeams :many
SELECT * FROM teams ORDER BY name;

-- name: RenameTeam :exec
UPDATE teams SET name = ?, updated_at = ? WHERE id = ?;
