-- name: ListEventTypes :many
SELECT * FROM event_types ORDER BY rowid;

-- name: CreateEventType :one
INSERT INTO event_types (id, title, description, duration_minutes)
VALUES (?, ?, ?, ?)
ON CONFLICT (id) DO NOTHING
RETURNING *;
