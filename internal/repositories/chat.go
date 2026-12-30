package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/db"
)

type ChatRepo struct {
	db *sql.DB
}

func NewChatRepo(db *db.Db) *ChatRepo {
	return &ChatRepo{db: db.DB}
}

// GetLang - язык чата. Пустая строка, если чат ещё не выбирал язык.
func (repo *ChatRepo) GetLang(ctx context.Context, chatID int64) (string, error) {
	var lang string
	err := repo.db.QueryRowContext(ctx, `SELECT lang FROM chats WHERE chat_id = $1`, chatID).Scan(&lang)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("chats get lang: %w", err)
	}
	return lang, nil
}

func (repo *ChatRepo) SetLang(ctx context.Context, chatID int64, lang string) error {
	_, err := repo.db.ExecContext(ctx, `
INSERT INTO chats (chat_id, lang, created_at, updated_at)
VALUES ($1, $2, now(), now())
ON CONFLICT (chat_id) DO UPDATE
SET lang = EXCLUDED.lang,
    updated_at = now()
`, chatID, lang)
	if err != nil {
		return fmt.Errorf("chats set lang: %w", err)
	}
	return nil
}

// SetSource - по какой ссылке пришли. Только для нового чата: если человек уже
// пользовался ботом, ссылка его не привела.
func (repo *ChatRepo) SetSource(ctx context.Context, chatID int64, source string) error {
	_, err := repo.db.ExecContext(ctx, `
UPDATE chats
SET source = $2
WHERE chat_id = $1 AND source IS NULL AND created_at > now() - interval '10 minutes'
`, chatID, source)
	if err != nil {
		return fmt.Errorf("chats set source: %w", err)
	}
	return nil
}

// InheritSource - группа получает источник того, кто добавил в неё бота
func (repo *ChatRepo) InheritSource(ctx context.Context, groupID, userID int64) error {
	_, err := repo.db.ExecContext(ctx, `
UPDATE chats g
SET source = p.source
FROM chats p
WHERE g.chat_id = $1 AND p.chat_id = $2 AND g.source IS NULL AND p.source IS NOT NULL
`, groupID, userID)
	if err != nil {
		return fmt.Errorf("chats inherit source: %w", err)
	}
	return nil
}
