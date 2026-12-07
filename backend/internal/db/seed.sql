-- Демо-типы встреч (docs/adr/0003): создаются только на пустой базе, одной командой.
INSERT INTO event_types (id, title, description, duration_minutes)
SELECT * FROM (
  VALUES
  ('intro', 'Знакомство', 'Короткий звонок, чтобы познакомиться', 15),
  ('consultation', 'Консультация', 'Разберём ваш вопрос за час', 60)
)
WHERE NOT EXISTS (SELECT 1 FROM event_types);
