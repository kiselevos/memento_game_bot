package game

import (
	"context"
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

func newStatsGame(t *testing.T, chatID int64) (*GameManager, *itStats) {
	t.Helper()
	var list []models.Task
	for id := int64(1); id <= 9; id++ {
		list = append(list, models.Task{ID: id, Text: string(rune('A' + id))})
	}
	stats := &itStats{createSessionID: 7}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: list})
	if _, err := gm.StartNewGameSession(chatID, User{ID: 1}, i18n.EN); err != nil {
		t.Fatal(err)
	}
	return gm, stats
}

func TestRoundRecords_AllOutcomes(t *testing.T) {
	gm, stats := newStatsGame(t, -1)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	round := func() {
		t.Helper()
		_, _, err := gm.StartNewRound(-1, 1)
		must(err)
	}
	photo := func(id int64) {
		t.Helper()
		_, _, err := gm.SubmitPhoto(-1, &User{ID: id}, "f")
		must(err)
	}

	round() // сменят
	round() // бросят после фото
	photo(1)
	round() // сыграют
	photo(1)
	photo(2)
	_, err := gm.StartVoting(-1, 1)
	must(err)
	for num := 1; num <= 2; num++ {
		_, _ = gm.RegisterVote(-1, &User{ID: 3}, num) // второй голос не засчитается
	}
	_, err = gm.FinishVoting(-1, 1)
	must(err)
	round() // перезапустят игру
	_, err = gm.RestartGameSession(-1, User{ID: 1}, i18n.RU, false)
	must(err)
	round() // разойдутся
	photo(1)
	gm.CloseIdle(time.Now().Add(2*time.Hour), time.Hour)
	round() // закончат игру
	must(gm.EndGame(-1, 1))

	want := []RoundRecord{
		{Lang: i18n.EN, Outcome: RoundSkipped},
		{Lang: i18n.EN, Outcome: RoundDropped, Photos: 1},
		{Lang: i18n.EN, Outcome: RoundPlayed, Photos: 2, Votes: 1},
		{Lang: i18n.EN, Outcome: RoundEnded},
		{Lang: i18n.RU, Outcome: RoundExpired, Photos: 1},
		{Lang: i18n.RU, Outcome: RoundEnded},
	}
	if len(stats.rounds) != len(want) {
		t.Fatalf("got %d rounds, want %d: %+v", len(stats.rounds), len(want), stats.rounds)
	}
	for i, got := range stats.rounds {
		if got.SessionID != 7 || got.TaskID == 0 || got.StartedAt.IsZero() || got.EndedAt.Before(got.StartedAt) {
			t.Errorf("round %d: bad record %+v", i, got)
		}
		if got.EndedAt.Sub(got.StartedAt) > time.Minute {
			t.Errorf("round %d: idle time must not count: %+v", i, got)
		}
		w := want[i]
		if got.Lang != w.Lang || got.Outcome != w.Outcome || got.Photos != w.Photos || got.Votes != w.Votes {
			t.Errorf("round %d: got %+v, want %+v", i, got, w)
		}
	}
}

func TestRoundRecords_NothingBetweenRoundsOrInPrivate(t *testing.T) {
	gm, stats := newStatsGame(t, -1) // игра без раундов
	_ = gm.EndGame(-1, 1)

	private, privateStats := newStatsGame(t, 5)
	_, _, _ = private.StartNewRound(5, 1)
	_ = private.EndGame(5, 1)

	if len(stats.rounds)+len(privateStats.rounds) != 0 {
		t.Errorf("unexpected rounds: %+v %+v", stats.rounds, privateStats.rounds)
	}
}
