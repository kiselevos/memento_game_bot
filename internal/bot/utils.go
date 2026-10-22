package bot

import (
	"fmt"
	"strings"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// RenderScore - таблица очков. perRound - очки раунда огоньками, иначе числом.
func RenderScore(m *i18n.Messages, title string, scores []game.PlayerScore, perRound bool) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s\n\n", title))
	for i, ps := range scores {
		name := m.Name(ps.UserName)
		if perRound {
			b.WriteString(fmt.Sprintf("%d. %s - %s\n", i+1, name, strings.Repeat("🔥", ps.Value)))
		} else {
			b.WriteString(fmt.Sprintf("%d. %s - %d 🔥\n", i+1, name, ps.Value))
		}
	}
	return b.String()
}

// Анимация загрузки
func WaitingAnimation(c telebot.Context, bot botinterface.BotInterface, t int, text string) {

	steps := []string{text, " " + text + ".", "  " + text + "..", "  " + text + "..."}

	msg, err := bot.Send(&telebot.Chat{ID: c.Chat().ID}, steps[0])
	if err != nil {
		return
	}

	for i := 0; i < t; i++ {
		time.Sleep(1 * time.Second)
		step := steps[i%len(steps)]
		bot.Edit(msg, step)
	}

	_ = bot.Delete(msg)
}
