-- +goose Up

INSERT INTO tasks (text, lang)
VALUES
('🗑 Фото чего-то, чего больше не существует.', 'ru'),
('🛠 Фото того, что ты сделал своими руками.', 'ru'),
('🤝 Фото, которое напоминает о человеке, даже если его нет в кадре.', 'ru'),
('🥇 Фото того, ради чего пришлось очень постараться.', 'ru'),
('📱 Фото, которое ты сделал специально для одного человека.', 'ru'),
('🅿️ Фото, которое ты сделал, чтобы что-то не забыть. (Помогло?)', 'ru'),
('😴 Фото спящего человека. (Он знает?)', 'ru'),
('👯 Самое старое фото с кем-то из тех, кто сейчас на созвоне.', 'ru'),
('👽 Фото, по которому инопланетяне будут судить о людях.', 'ru'),
('[БЛИЦ] 🪟 Фото вида из ближайшего окна.', 'ru'),
('🗑 A photo of something that no longer exists.', 'en'),
('🛠 A photo of something you made with your own hands.', 'en'),
('🤝 A photo that reminds you of someone, even if they''re not in it.', 'en'),
('🥇 A photo of something you had to work really hard for.', 'en'),
('📱 A photo you took especially for one person.', 'en'),
('🅿️ A photo you took so you wouldn''t forget something. (Did it help?)', 'en'),
('😴 A photo of someone sleeping. (Do they know?)', 'en'),
('👯 The oldest photo of you with someone on this call.', 'en'),
('👽 A photo aliens will judge humanity by.', 'en'),
('[BLITZ] 🪟 A photo of the view from the nearest window.', 'en')
ON CONFLICT (text) DO NOTHING;

-- +goose Down

DELETE FROM tasks WHERE text IN (
'🗑 Фото чего-то, чего больше не существует.',
'🛠 Фото того, что ты сделал своими руками.',
'🤝 Фото, которое напоминает о человеке, даже если его нет в кадре.',
'🥇 Фото того, ради чего пришлось очень постараться.',
'📱 Фото, которое ты сделал специально для одного человека.',
'🅿️ Фото, которое ты сделал, чтобы что-то не забыть. (Помогло?)',
'😴 Фото спящего человека. (Он знает?)',
'👯 Самое старое фото с кем-то из тех, кто сейчас на созвоне.',
'👽 Фото, по которому инопланетяне будут судить о людях.',
'[БЛИЦ] 🪟 Фото вида из ближайшего окна.',
'🗑 A photo of something that no longer exists.',
'🛠 A photo of something you made with your own hands.',
'🤝 A photo that reminds you of someone, even if they''re not in it.',
'🥇 A photo of something you had to work really hard for.',
'📱 A photo you took especially for one person.',
'🅿️ A photo you took so you wouldn''t forget something. (Did it help?)',
'😴 A photo of someone sleeping. (Do they know?)',
'👯 The oldest photo of you with someone on this call.',
'👽 A photo aliens will judge humanity by.',
'[BLITZ] 🪟 A photo of the view from the nearest window.'
);
