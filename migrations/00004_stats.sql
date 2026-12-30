-- +goose Up

-- =========================
-- rounds: история раундов в группах, без имён и фото
-- =========================
CREATE TABLE IF NOT EXISTS rounds (
  id         BIGSERIAL PRIMARY KEY,
  session_id BIGINT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  task_id    BIGINT REFERENCES tasks(id) ON DELETE SET NULL,
  lang       TEXT NOT NULL, -- язык заданий
  outcome    TEXT NOT NULL, -- played, skipped, dropped, ended, expired
  photos     INTEGER NOT NULL DEFAULT 0,
  votes      INTEGER NOT NULL DEFAULT 0,
  started_at TIMESTAMPTZ NOT NULL,
  ended_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rounds_session_id ON rounds(session_id);
CREATE INDEX IF NOT EXISTS idx_rounds_task_id ON rounds(task_id);

-- По какой ссылке пришли: t.me/<бот>?start=<метка>. NULL - без метки
ALTER TABLE chats ADD COLUMN IF NOT EXISTS source TEXT;

-- +goose Down

ALTER TABLE chats DROP COLUMN IF EXISTS source;

DROP TABLE IF EXISTS rounds;
