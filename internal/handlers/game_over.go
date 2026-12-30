package handlers

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// GameOverNotifier - пишет админам бота после каждой игры в группе
func GameOverNotifier(bot botinterface.BotInterface, adminsID []int64) func(game.GameSummary) {
	return func(s game.GameSummary) {
		text := gameOverText(s)
		for _, id := range adminsID {
			if _, err := bot.Send(&telebot.User{ID: id}, text); err != nil {
				slog.Default().Warn("game over message not sent", "err", err)
			}
		}
	}
}

func gameOverText(s game.GameSummary) string {
	lang := string(s.Lang)
	switch s.Lang {
	case i18n.RU:
		lang = "на русском"
	case i18n.EN:
		lang = "на английском"
	}
	return fmt.Sprintf("🎉 Сыграли игру: %s, %s, %s, %s",
		plural(s.Players, "игрок", "игрока", "игроков"),
		plural(s.Rounds, "раунд", "раунда", "раундов"),
		plural(max(1, int(math.Round(s.Duration.Minutes()))), "минута", "минуты", "минут"),
		lang)
}

// plural - число со словом в нужной форме: 1 игрок, 2 игрока, 5 игроков
func plural(n int, one, few, many string) string {
	word := many
	if n%100 < 11 || n%100 > 14 {
		switch n % 10 {
		case 1:
			word = one
		case 2, 3, 4:
			word = few
		}
	}
	return fmt.Sprintf("%d %s", n, word)
}
