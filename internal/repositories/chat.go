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
