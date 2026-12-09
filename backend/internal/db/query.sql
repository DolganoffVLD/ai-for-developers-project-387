-- name: ListEventTypes :many
SELECT * FROM event_types ORDER BY rowid;

-- name: GetEventType :one
SELECT * FROM event_types WHERE id = ?;

-- name: CreateEventType :one
INSERT INTO event_types (id, title, description, duration_minutes)
VALUES (?, ?, ?, ?)
ON CONFLICT (id) DO NOTHING
RETURNING *;

-- name: ListBusyIntervals :many
SELECT start_at, end_at FROM bookings WHERE end_at > sqlc.arg(now) ORDER BY start_at;

-- name: CreateBookingIfFree :one
INSERT INTO bookings (event_type_id, start_at, end_at, guest_name, guest_email, guest_comment, created_at)
SELECT sqlc.arg(event_type_id), sqlc.arg(start_at), sqlc.arg(end_at), sqlc.arg(guest_name), sqlc.arg(guest_email), sqlc.arg(guest_comment), sqlc.arg(created_at)
WHERE NOT EXISTS (
  SELECT 1 FROM bookings b
  WHERE b.start_at < sqlc.arg(end_at) AND sqlc.arg(start_at) < b.end_at
)
RETURNING *;

-- name: ListUpcomingBookings :many
SELECT sqlc.embed(b), sqlc.embed(e)
FROM bookings b JOIN event_types e ON e.id = b.event_type_id
WHERE b.end_at > sqlc.arg(now)
ORDER BY b.start_at;
