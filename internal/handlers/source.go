package handlers

import (
	"context"
	"log/slog"
	"regexp"
	"time"
)

// SourceStore - откуда пришли люди и группы (БД)
type SourceStore interface {
	SetSource(ctx context.Context, chatID int64, source string) error
	InheritSource(ctx context.Context, groupID, userID int64) error
}

// sourceRe - метка из ссылки t.me/<бот>?start=<метка>. Её может подставить кто угодно, поэтому проверяем.
var sourceRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

func (gh *GameHandlers) saveSource(chatID int64, source string) {
	if gh.Sources == nil || !sourceRe.MatchString(source) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := gh.Sources.SetSource(ctx, chatID, source); err != nil {
		slog.Default().Warn("save source failed", "chat_id", chatID, "err", err)
	}
}

func (gh *GameHandlers) inheritSource(groupID, userID int64) {
	if gh.Sources == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := gh.Sources.InheritSource(ctx, groupID, userID); err != nil {
		slog.Default().Warn("inherit source failed", "chat_id", groupID, "err", err)
	}
}
