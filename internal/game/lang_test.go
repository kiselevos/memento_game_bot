package game

import (
	"context"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

// langTasks - задания отдельно для каждого языка
type langTasks struct {
	byLang map[string][]models.Task
}

func (ts *langTasks) GetActiveTaskList(ctx context.Context, lang string, category *string) ([]models.Task, error) {
	out := make([]models.Task, len(ts.byLang[lang]))
	copy(out, ts.byLang[lang])
	return out, nil
}

func newLangManager() *GameManager {
	return NewGameManager(context.Background(), &itStats{createSessionID: 1}, &langTasks{byLang: map[string][]models.Task{
		"ru": {{ID: 1, Text: "задание"}},
		"en": {{ID: 2, Text: "task"}},
	}})
}

func TestGameManager_StartNewGameSession_LoadsTasksInLang(t *testing.T) {
	gm := newLangManager()
	host := User{ID: 1, FirstName: "Host"}

	if _, err := gm.StartNewGameSession(10, host, i18n.EN); err != nil {
		t.Fatalf("start error: %v", err)
	}
	_, task, err := gm.StartNewRound(10, host.ID)
	if err != nil {
		t.Fatalf("round error: %v", err)
	}
	if task != "task" {
		t.Fatalf("task=%q, want english task", task)
	}
}

func TestGameManager_SwitchTaskLang_BeforeFirstRound(t *testing.T) {
	gm := newLangManager()
	host := User{ID: 1, FirstName: "Host"}

	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}
	_ = gm.SetIntroMsgID(10, 555)

	res, err := gm.SwitchTaskLang(10, i18n.EN)
	if err != nil {
		t.Fatalf("switch error: %v", err)
	}
	if !res.Reloaded || res.IntroMsgID != 555 || res.Host.ID != host.ID {
		t.Fatalf("switch result=%+v, want reloaded with intro 555", res)
	}

	_, task, err := gm.StartNewRound(10, host.ID)
	if err != nil {
		t.Fatalf("round error: %v", err)
	}
	if task != "task" {
		t.Fatalf("task=%q, want english task after switch", task)
	}
}

func TestGameManager_SwitchTaskLang_AfterRoundStartedKeepsTasks(t *testing.T) {
	gm := newLangManager()
	host := User{ID: 1, FirstName: "Host"}

	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}
	if _, _, err := gm.StartNewRound(10, host.ID); err != nil {
		t.Fatalf("round error: %v", err)
	}

	res, err := gm.SwitchTaskLang(10, i18n.EN)
	if err != nil {
		t.Fatalf("switch error: %v", err)
	}
	if res.Reloaded || !res.NextGame {
		t.Fatalf("switch result=%+v, want kept until next game", res)
	}

	_ = gm.DoWithSession(10, func(s *GameSession) error {
		if s.Lang != i18n.RU {
			t.Fatalf("session lang=%q, want ru", s.Lang)
		}
		return nil
	})
}
