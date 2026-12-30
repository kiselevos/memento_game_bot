package game

import (
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

func TestGameOver_AllWaysToFinish(t *testing.T) {
	const chat = int64(-1)
	finish := map[string]func(gm *GameManager){
		"end":     func(gm *GameManager) { _ = gm.EndGame(chat, 1) },
		"restart": func(gm *GameManager) { _, _ = gm.RestartGameSession(chat, User{ID: 1}, i18n.RU, false) },
		"idle": func(gm *GameManager) {
			gm.CloseIdle(time.Now().Add(2*time.Hour), time.Hour) // раунда нет, игра ещё ждёт
			gm.CloseIdle(time.Now().Add(26*time.Hour), time.Hour)
		},
	}
	for name, fn := range finish {
		t.Run(name, func(t *testing.T) {
			gm, _ := newStatsGame(t, chat)
			got := make(chan GameSummary, 5)
			gm.OnGameOver = func(s GameSummary) { got <- s }

			_, _, _ = gm.StartNewRound(chat, 1)
			for id := int64(1); id <= 2; id++ {
				_, _, _ = gm.SubmitPhoto(chat, &User{ID: id}, "f")
			}
			_, _ = gm.StartVoting(chat, 1)
			_, _ = gm.FinishVoting(chat, 1)
			fn(gm)

			select {
			case s := <-got:
				if s.Players != 2 || s.Rounds != 1 || s.Lang != i18n.EN || s.Duration < 0 || s.Duration > time.Minute {
					t.Errorf("bad summary: %+v", s)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no message after the game")
			}
			time.Sleep(20 * time.Millisecond)
			if len(got) != 0 {
				t.Error("one game must give one message")
			}
		})
	}
}

func TestGameOver_SilentWithoutPhotosOrInPrivate(t *testing.T) {
	for _, chat := range []int64{-1, 5} {
		gm, _ := newStatsGame(t, chat)
		gm.OnGameOver = func(s GameSummary) { t.Errorf("chat %d: unexpected message %+v", chat, s) }
		_, _, _ = gm.StartNewRound(chat, 1)
		if chat > 0 {
			_, _, _ = gm.SubmitPhoto(chat, &User{ID: 1}, "f")
		}
		_ = gm.EndGame(chat, 1)
	}
	time.Sleep(50 * time.Millisecond)
}
