package game

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/models"
)

const testIdle = 3 * time.Hour

func newIdleGame(t *testing.T, stats *fakeStats) *GameManager {
	t.Helper()
	gm := NewGameManager(context.Background(), stats, &fakeTaskStore{tasks: []models.Task{{ID: 1, Text: "a"}, {ID: 2, Text: "b"}}})
	mustStartSession(t, gm, -1, User{ID: 1, FirstName: "Host"})
	return gm
}

func mustRound(t *testing.T, gm *GameManager) {
	t.Helper()
	if _, _, err := gm.StartNewRound(-1, 1); err != nil {
		t.Fatalf("StartNewRound: %v", err)
	}
	for id := int64(1); id <= 2; id++ {
		if _, _, err := gm.SubmitPhoto(-1, &User{ID: id, FirstName: "P"}, "file"); err != nil {
			t.Fatalf("SubmitPhoto: %v", err)
		}
	}
}

func TestCloseIdle_ActiveRoundIsKept(t *testing.T) {
	gm := newIdleGame(t, &fakeStats{})
	mustRound(t, gm)

	if got := gm.CloseIdle(time.Now().Add(testIdle-time.Minute), testIdle); len(got) != 0 {
		t.Fatalf("round closed too early: %+v", got)
	}
	if _, err := gm.StartVoting(-1, 1); err != nil {
		t.Fatalf("round must still work: %v", err)
	}
}

func TestCloseIdle_OpenRoundDropsPhotosAndKeepsGame(t *testing.T) {
	gm := newIdleGame(t, &fakeStats{})
	mustRound(t, gm)
	_ = gm.SaveSystemMsgID(-1, 77)

	got := gm.CloseIdle(time.Now().Add(testIdle+time.Minute), testIdle)
	if len(got) != 1 || got[0].ChatID != -1 {
		t.Fatalf("want one expired round, got %+v", got)
	}
	if len(got[0].Scores) != 0 {
		t.Fatalf("nobody scored, got %+v", got[0].Scores)
	}
	if ids := got[0].Cleanup.SystemMsgIDs; len(ids) != 1 || ids[0] != 77 {
		t.Fatalf("old buttons must be cleaned, got %v", ids)
	}

	// Обычные фото в чате бот больше не трогает, старые показать нельзя
	if _, _, err := gm.SubmitPhoto(-1, &User{ID: 2}, "holiday"); !errors.Is(err, ErrRoundNotActive) {
		t.Fatalf("photo must be ignored, got %v", err)
	}
	if _, err := gm.StartVoting(-1, 1); err == nil {
		t.Fatal("dropped photos must not be shown")
	}

	// Второй раз сообщение не приходит
	if again := gm.CloseIdle(time.Now().Add(testIdle+2*time.Minute), testIdle); len(again) != 0 {
		t.Fatalf("round reported twice: %+v", again)
	}
	mustRound(t, gm) // ведущий может продолжить
}

func TestCloseIdle_VotingKeepsVotes(t *testing.T) {
	stats := &fakeStats{}
	gm := newIdleGame(t, stats)
	mustRound(t, gm)
	photos, err := gm.StartVoting(-1, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range photos {
		if p.UserID == 2 {
			if _, err := gm.RegisterVote(-1, &User{ID: 1}, p.Num); err != nil {
				t.Fatal(err)
			}
		}
	}

	got := gm.CloseIdle(time.Now().Add(testIdle+time.Minute), testIdle)
	if len(got) != 1 || len(got[0].Scores) != 1 || got[0].Scores[0].UserID != 2 || got[0].Scores[0].Value != 1 {
		t.Fatalf("vote must stay in the score, got %+v", got)
	}
	if stats.usersVotesUpdateCalls != 1 {
		t.Fatalf("vote stats calls=%d, want 1", stats.usersVotesUpdateCalls)
	}
}

func TestCloseIdle_BetweenRoundsIsSilentThenGameEnds(t *testing.T) {
	stats := &fakeStats{createSessionID: 5}
	gm := newIdleGame(t, stats)

	if got := gm.CloseIdle(time.Now().Add(testIdle+time.Hour), testIdle); len(got) != 0 {
		t.Fatalf("no open round, nothing to report: %+v", got)
	}
	if _, err := gm.GetTotalScore(-1); err != nil {
		t.Fatalf("game must be alive: %v", err)
	}

	if got := gm.CloseIdle(time.Now().Add(testIdle+gameIdleExtra+time.Minute), testIdle); len(got) != 0 {
		t.Fatalf("game must end silently: %+v", got)
	}
	if _, err := gm.GetTotalScore(-1); !errors.Is(err, ErrNoSession) {
		t.Fatalf("game must be closed, got %v", err)
	}
	if stats.finishedChatID != 5 {
		t.Fatalf("session record must be finished, got %d", stats.finishedChatID)
	}
}

func TestDo_ForgetsChatsWithoutGame(t *testing.T) {
	gm := newIdleGame(t, &fakeStats{})
	for id := int64(1); id <= 100; id++ {
		_, _, _ = gm.SubmitPhoto(id, &User{ID: 1}, "file")
	}
	if len(gm.actors) != 1 {
		t.Fatalf("only the chat with a game must stay in memory, got %d", len(gm.actors))
	}
	if err := gm.EndGame(-1, 1); err != nil {
		t.Fatal(err)
	}
	if len(gm.actors) != 0 {
		t.Fatalf("finished game must be forgotten, got %d", len(gm.actors))
	}
}
