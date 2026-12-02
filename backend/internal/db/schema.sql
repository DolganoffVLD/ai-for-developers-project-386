-- Схема применяется при каждом старте (db.Open): база эфемерна, миграций нет (docs/adr/0003).

CREATE TABLE IF NOT EXISTS event_types (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  -- Пустая строка — описания нет.
  description TEXT NOT NULL DEFAULT '',
  duration_minutes INTEGER NOT NULL
);
