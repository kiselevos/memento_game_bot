package game

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

func TestGameManager_StartNewGameSession_RejectsExisting(t *testing.T) {
	stats := &itStats{createSessionID: 1}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: []models.Task{{ID: 1, Text: "T"}}})

	host := User{ID: 1, FirstName: "Host"}
	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("first start error: %v", err)
	}
	if _, err := gm.StartNewGameSession(10, User{ID: 2}, i18n.RU); !errors.Is(err, ErrSessionExists) {
		t.Fatalf("second start: want ErrSessionExists, got %v", err)
	}
	if got := atomic.LoadInt64(&stats.createSessionCalls); got != 1 {
		t.Fatalf("CreateSessionRecord calls=%d, want 1", got)
	}
}

func TestGameManager_StartNewGameSession_ConcurrentCreatesOne(t *testing.T) {
	stats := &itStats{createSessionID: 1}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: []models.Task{{ID: 1, Text: "T"}}})

	const N = 20
	var ok int64
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func(id int64) {
			defer wg.Done()
			if _, err := gm.StartNewGameSession(10, User{ID: id}, i18n.RU); err == nil {
				atomic.AddInt64(&ok, 1)
			}
		}(int64(i + 1))
	}
	wg.Wait()

	if ok != 1 {
		t.Fatalf("successful starts=%d, want 1", ok)
	}
	if got := atomic.LoadInt64(&stats.createSessionCalls); got != 1 {
		t.Fatalf("CreateSessionRecord calls=%d, want 1", got)
	}
}

func TestGameManager_RestartGameSession_OnlyHost(t *testing.T) {
	stats := &itStats{createSessionID: 5}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: []models.Task{{ID: 1, Text: "T"}}})

	host := User{ID: 1, FirstName: "Host"}
	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}

	if _, err := gm.RestartGameSession(10, User{ID: 2}, i18n.RU, false); !errors.Is(err, ErrOnlyHost) {
		t.Fatalf("restart by non-host: want ErrOnlyHost, got %v", err)
	}
	if got := atomic.LoadInt64(&stats.finishCalls); got != 0 {
		t.Fatalf("FinishSessionRecord calls=%d, want 0", got)
	}

	if _, err := gm.RestartGameSession(10, host, i18n.RU, false); err != nil {
		t.Fatalf("restart by host error: %v", err)
	}
	if got := atomic.LoadInt64(&stats.finishCalls); got != 1 {
		t.Fatalf("FinishSessionRecord calls=%d, want 1 (старая сессия должна закрываться)", got)
	}
	if got := atomic.LoadInt64(&stats.finishedSessionID); got != 5 {
		t.Fatalf("finished session id=%d, want 5", got)
	}
}

func TestGameManager_StartNewRound_DuringVoteRejected(t *testing.T) {
	gm := NewGameManager(context.Background(), &itStats{createSessionID: 1}, &itTasks{tasks: []models.Task{{ID: 1, Text: "T1"}, {ID: 2, Text: "T2"}}})

	host := User{ID: 1, FirstName: "Host"}
	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}
	if _, _, err := gm.StartNewRound(10, host.ID); err != nil {
		t.Fatalf("round error: %v", err)
	}
	if _, _, err := gm.SubmitPhoto(10, &host, "f"); err != nil {
		t.Fatalf("photo error: %v", err)
	}
	if _, err := gm.StartVoting(10, host.ID); err != nil {
		t.Fatalf("vote error: %v", err)
	}

	if _, _, err := gm.StartNewRound(10, host.ID); !errors.Is(err, ErrWrongState) {
		t.Fatalf("round during vote: want ErrWrongState, got %v", err)
	}

	_ = gm.DoWithSession(10, func(s *GameSession) error {
		if s.FSM.Current() != VoteState {
			t.Fatalf("state=%q, want %q", s.FSM.Current(), VoteState)
		}
		if len(s.Tasks) != 1 {
			t.Fatalf("tasks left=%d, want 1 (задание не должно расходоваться)", len(s.Tasks))
		}
		return nil
	})
}

func TestGameSession_StartNewRound_NoTasksKeepsState(t *testing.T) {
	s := &GameSession{FSM: NewFSM(), UsersPhoto: map[int64]string{1: "f"}}
	s.FSM.ForceState(RoundStartState)

	if _, _, _, err := s.StartNewRound(); !errors.Is(err, ErrNoTasksLeft) {
		t.Fatalf("want ErrNoTasksLeft, got %v", err)
	}
	if len(s.UsersPhoto) != 1 {
		t.Fatalf("photos were reset on failed round start")
	}
}

func TestGameManager_ActorPanicReturnsError(t *testing.T) {
	gm := NewGameManager(context.Background(), &itStats{}, &itTasks{})

	err := gm.Do(10, func(a *chatActor) error { panic("boom") })
	if !errors.Is(err, ErrInvariantViolation) {
		t.Fatalf("want ErrInvariantViolation, got %v", err)
	}

	// actor продолжает работать после паники
	if err := gm.Do(10, func(a *chatActor) error { return nil }); err != nil {
		t.Fatalf("actor dead after panic: %v", err)
	}
}

func TestGameManager_RestartGameSession_ChatAdminBecomesHost(t *testing.T) {
	stats := &itStats{createSessionID: 5}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: []models.Task{{ID: 1, Text: "T"}}})

	if _, err := gm.StartNewGameSession(10, User{ID: 1, FirstName: "Host"}, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}

	admin := User{ID: 2, FirstName: "Admin"}
	if _, err := gm.RestartGameSession(10, admin, i18n.RU, true); err != nil {
		t.Fatalf("restart by chat admin error: %v", err)
	}
	if got := atomic.LoadInt64(&stats.finishCalls); got != 1 {
		t.Fatalf("FinishSessionRecord calls=%d, want 1", got)
	}

	_ = gm.DoWithSession(10, func(s *GameSession) error {
		if s.Host.ID != admin.ID {
			t.Fatalf("host=%d, want admin %d", s.Host.ID, admin.ID)
		}
		return nil
	})
}

func TestGameManager_FinishVotingIfActive(t *testing.T) {
	stats := &fakeStats{createSessionID: 1}
	gm := NewGameManager(context.Background(), stats, &itTasks{tasks: []models.Task{{ID: 1, Text: "T1"}, {ID: 2, Text: "T2"}}})

	host := User{ID: 1, FirstName: "Host"}
	p2 := User{ID: 2, FirstName: "Alice"}
	if _, err := gm.StartNewGameSession(10, host, i18n.RU); err != nil {
		t.Fatalf("start error: %v", err)
	}
	if _, _, err := gm.StartNewRound(10, host.ID); err != nil {
		t.Fatalf("round error: %v", err)
	}

	// Голосования нет - ничего не делаем
	if _, finished, err := gm.FinishVotingIfActive(10, host.ID); err != nil || finished {
		t.Fatalf("no voting: finished=%v err=%v, want false/nil", finished, err)
	}

	_, _, _ = gm.SubmitPhoto(10, &host, "f1")
	_, _, _ = gm.SubmitPhoto(10, &p2, "f2")
	photos, err := gm.StartVoting(10, host.ID)
	if err != nil {
		t.Fatalf("vote error: %v", err)
	}
	for _, p := range photos {
		if p.UserID == p2.ID {
			_, _ = gm.RegisterVote(10, &host, p.Num)
		}
	}

	scores, finished, err := gm.FinishVotingIfActive(10, host.ID)
	if err != nil || !finished {
		t.Fatalf("active voting: finished=%v err=%v, want true/nil", finished, err)
	}
	if len(scores) != 1 || scores[0].UserID != p2.ID || scores[0].Value != 1 {
		t.Fatalf("scores=%+v, want Alice=1", scores)
	}
	if got := atomic.LoadInt64(&stats.usersVotesUpdateCalls); got != 1 {
		t.Fatalf("UsersVotesStatsUpdate calls=%d, want 1", got)
	}

	// После автозавершения новый раунд стартует
	round, _, err := gm.StartNewRound(10, host.ID)
	if err != nil {
		t.Fatalf("round after auto finish error: %v", err)
	}
	if round != 2 {
		t.Fatalf("round=%d, want 2", round)
	}
}
