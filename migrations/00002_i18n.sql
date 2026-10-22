-- +goose Up

-- =========================
-- tasks: язык задания
-- =========================
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS lang TEXT NOT NULL DEFAULT 'ru';

CREATE INDEX IF NOT EXISTS idx_tasks_lang_is_active ON tasks(lang, is_active);

INSERT INTO tasks (text, lang)
VALUES
('📸 The first food photo you find in your gallery.', 'en'),
('🧍 A photo you took alone, just for yourself. Why did you take it?', 'en'),
('🏆 A photo you''re proud of. (Basically, I''m Stanley Kubrick!)', 'en'),
('🐾 A photo of an animal that isn''t yours.', 'en'),
('❓ A photo that''s really hard to explain. (What is even going on here?)', 'en'),
('😬 A photo that would be awkward to accidentally show your coworkers.', 'en'),
('🤦 A photo where you look nothing like you wanted to.', 'en'),
('🕺 A photo with a weird pose.', 'en'),
('📖 A photo with a story. Tell us what happened behind the scenes.', 'en'),
('💃 A photo where you love how you look. Simply wow!', 'en'),
('🐸 A photo that could become a meme.', 'en'),
('😲 A photo where you weren''t ready. (Caught off guard.)', 'en'),
('🤳 A failed selfie.', 'en'),
('🧒 A photo of young you, fresh as a daisy.', 'en'),
('👨‍🔬 A photo where you look like a total expert. (In whatever field.)', 'en'),
('🌴 A photo where you''re living your best life. Total chill.', 'en'),
('🏙 A photo any tourist in your city could have taken.', 'en'),
('👪 A photo (or e-card) your relatives sent you.', 'en'),
('🛍 A photo of you in something new you bought yourself.', 'en'),
('🎬 A photo where you look like a movie character. (Comedy? Thriller?)', 'en'),
('🧠 A photo that perfectly sums up your personality.', 'en'),
('🕰 A photo that makes you nostalgic.', 'en'),
('💌 A photo that could be sent as a postcard.', 'en'),
('🧭 A photo from an unexpected place. How did you end up there?', 'en'),
('📢 A photo that looks like an ad. Sell us this moment!', 'en'),
('📆 A photo that sums up your day today.', 'en'),
('💿 A photo that could be your album cover. (What genre?)', 'en'),
('📚 A photo that could go in a textbook. (Which subject?)', 'en'),
('🧤 A photo of someone hugging you.', 'en'),
('📎 A photo you keep "just in case".', 'en'),
('📦 A photo you meant to delete but forgot.', 'en'),
('🫣 A photo you''d never show your parents.', 'en'),
('[BLITZ] 🖥 A screenshot of your phone screen.', 'en'),
('[BLITZ] 🚰 A photo of your kitchen sink right now.', 'en'),
('[BLITZ] 🧊 A photo of what''s inside your fridge.', 'en'),
('[BLITZ] ⏱ The 10th photo in your gallery.', 'en'),
('[BLITZ] 📺 A screenshot of the first video YouTube recommends you.', 'en'),
('[BLITZ] 🍿 The poster of a movie that scared the hell out of you as a kid.', 'en'),
('[BLITZ] 🎬 The poster of the last movie or show you watched.', 'en'),
('[BLITZ] 🧒 A photo of your childhood celebrity crush.', 'en'),
('[BLITZ] 🔎 A screenshot of your recent Google searches.', 'en'),
('[BLITZ] 👑 A celebrity you wouldn''t say no to a very private date with.', 'en'),
('[BLITZ] 😂 A screenshot of your favorite meme.', 'en')
ON CONFLICT (text) DO NOTHING;

-- =========================
-- chats: выбранный язык чата
-- =========================
CREATE TABLE IF NOT EXISTS chats (
  chat_id    BIGINT PRIMARY KEY,
  lang       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE IF EXISTS chats;

DELETE FROM tasks WHERE lang = 'en';

DROP INDEX IF EXISTS idx_tasks_lang_is_active;

ALTER TABLE tasks DROP COLUMN IF EXISTS lang;
