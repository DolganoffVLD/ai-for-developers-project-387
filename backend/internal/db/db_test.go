package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// oldSchema — схема bookings до появления guest_comment, с существующей записью.
const oldSchema = `
CREATE TABLE IF NOT EXISTS event_types (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  duration_minutes INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS bookings (
  id INTEGER PRIMARY KEY,
  event_type_id TEXT NOT NULL REFERENCES event_types (id),
  start_at INTEGER NOT NULL,
  end_at INTEGER NOT NULL,
  guest_name TEXT NOT NULL,
  guest_email TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS bookings_start_at ON bookings (start_at);
INSERT INTO event_types (id, title, description, duration_minutes)
VALUES ('consultation', 'Консультация', 'Разберём ваш вопрос за час', 60);
INSERT INTO bookings (event_type_id, start_at, end_at, guest_name, guest_email, created_at)
VALUES ('consultation', 100, 160, 'Анна', 'anna@example.com', 50);
`

func TestOpenAddsGuestCommentToOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(oldSchema); err != nil {
		t.Fatalf("создать старую базу: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	// oldBooking проверяет, что запись старой базы на месте и комментарий у неё пуст.
	oldBooking := func(conn *sql.DB) {
		t.Helper()
		var name, comment string
		err := conn.QueryRowContext(t.Context(),
			"SELECT guest_name, guest_comment FROM bookings WHERE id = 1").Scan(&name, &comment)
		if err != nil {
			t.Fatalf("прочитать старую запись: %v", err)
		}
		if name != "Анна" || comment != "" {
			t.Errorf("старая запись = %q %q, want %q %q", name, comment, "Анна", "")
		}
	}

	conn, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("открыть старую базу: %v", err)
	}
	oldBooking(conn)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}

	// Повторное открытие не ломает базу и не меняет данные.
	conn, err = Open(t.Context(), path)
	if err != nil {
		t.Fatalf("повторно открыть базу: %v", err)
	}
	defer func() { _ = conn.Close() }()
	oldBooking(conn)
}
