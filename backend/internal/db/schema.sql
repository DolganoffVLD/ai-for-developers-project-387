-- Схема применяется при каждом старте (db.Open): база эфемерна, миграций нет (docs/adr/0003).

CREATE TABLE IF NOT EXISTS event_types (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  -- Пустая строка — описания нет.
  description TEXT NOT NULL DEFAULT '',
  duration_minutes INTEGER NOT NULL
);

-- Время — секунды Unix в UTC. Интервалы [start_at, end_at) не пересекаются:
-- это обеспечивает команда записи CreateBookingIfFree (docs/adr/0006).
CREATE TABLE IF NOT EXISTS bookings (
  id INTEGER PRIMARY KEY,
  event_type_id TEXT NOT NULL REFERENCES event_types (id),
  start_at INTEGER NOT NULL,
  -- Начало плюс длительность типа встречи в момент записи.
  end_at INTEGER NOT NULL,
  guest_name TEXT NOT NULL,
  -- В нижнем регистре.
  guest_email TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS bookings_start_at ON bookings (start_at);
