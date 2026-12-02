-- name: CreateOwner :one
INSERT INTO owners (name, email, username, password_hash, created_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: CreateSession :exec
INSERT INTO sessions (token, owner_id, expires_at) VALUES (?, ?, ?);

-- name: GetSessionOwner :one
SELECT owners.*
FROM sessions
JOIN owners ON owners.id = sessions.owner_id
WHERE sessions.token = ? AND sessions.expires_at > ?;

-- name: GetOwnerByUsernameOrEmail :one
SELECT * FROM owners WHERE username = sqlc.arg(login) OR email = sqlc.arg(login);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = ?;
