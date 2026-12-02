-- name: ListEventTypes :many
SELECT * FROM event_types ORDER BY rowid;

-- name: GetEventType :one
SELECT * FROM event_types WHERE id = ?;

-- name: CreateEventType :one
INSERT INTO event_types (id, title, description, duration_minutes)
VALUES (?, ?, ?, ?)
ON CONFLICT (id) DO NOTHING
RETURNING *;
