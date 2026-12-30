package game

import (
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

// GameSummary - итог игры для админа бота, без имён и группы
type GameSummary struct {
	Players  int // прислали хотя бы одно фото
	Rounds   int // доиграли до конца голосования
	Duration time.Duration
	Lang     i18n.Lang
}

// summary - nil, если фото никто не прислал или играли в личке: это пробы
func (s *GameSession) summary() *GameSummary {
	if len(s.UserNames) == 0 || !isGroupChat(s.ChatID) {
		return nil
	}
	return &GameSummary{
		Players:  len(s.UserNames),
		Rounds:   s.CountRounds - 1, // счётчик начинается с 1
		Duration: s.PlayedUntil.Sub(s.StartedAt),
		Lang:     s.Lang,
	}
}

func (gm *GameManager) gameOver(s *GameSummary) {
	if s != nil && gm.OnGameOver != nil {
		go gm.OnGameOver(*s) // не задерживаем итоги в чате игры
	}
}
