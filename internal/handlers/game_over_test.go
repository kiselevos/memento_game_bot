package handlers

import (
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

func TestGameOverNotifier(t *testing.T) {
	b := &chatBot{texts: map[int]string{}, buttons: map[int]bool{}}
	notify := GameOverNotifier(b, []int64{7})

	notify(game.GameSummary{Players: 4, Rounds: 9, Duration: 45 * time.Minute, Lang: i18n.RU})
	notify(game.GameSummary{Players: 21, Rounds: 12, Duration: 10 * time.Second, Lang: i18n.EN})

	for id, want := range map[int]string{
		1: "🎉 Сыграли игру: 4 игрока, 9 раундов, 45 минут, на русском",
		2: "🎉 Сыграли игру: 21 игрок, 12 раундов, 1 минута, на английском",
	} {
		if b.texts[id] != want {
			t.Errorf("got %q, want %q", b.texts[id], want)
		}
	}
}
