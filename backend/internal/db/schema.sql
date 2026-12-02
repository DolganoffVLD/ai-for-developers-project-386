-- Схема применяется при каждом старте (db.Open): база эфемерна, миграций нет (docs/adr/0003).

CREATE TABLE IF NOT EXISTS owners (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  -- Почта и логин хранятся в нижнем регистре, поэтому UNIQUE не зависит от регистра.
  email TEXT NOT NULL UNIQUE,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  owner_id INTEGER NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
  expires_at INTEGER NOT NULL
);
