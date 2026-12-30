package game

import (
	"context"
	"time"
)

// gameIdleExtra - сколько игра без раунда ещё ждёт продолжения, прежде чем закрыться
const gameIdleExtra = 24 * time.Hour

// idleCheckEvery - как часто ищем заброшенные игры
const idleCheckEvery = time.Minute

// ExpiredRound - раунд, закрытый из-за того, что игроки разошлись
type ExpiredRound struct {
	ChatID  int64
	Scores  []PlayerScore // общий счёт игры
	Cleanup CleanupIDs    // сообщения раунда, с которых надо убрать кнопки
}

// touch - в игре что-то произошло, отсчёт тишины начинается заново
func (s *GameSession) touch() {
	s.LastActivity = time.Now()
}

// closeIdleRound - закрывает раунд без показа фото. false, если раунд не открыт.
// Если голосование уже шло, отданные голоса остаются в счёте.
func (s *GameSession) closeIdleRound() bool {
	switch s.FSM.Current() {
	case RoundStartState:
		if err := s.FSM.Trigger(EventCloseRound); err != nil {
			return false
		}
	case VoteState:
		if err := s.FinishVoting(); err != nil {
			return false
		}
	default:
		return false
	}

	s.RoundStartedAt = time.Time{}
	s.UsersPhoto = make(map[int64]string)
	s.IndexPhotoToUser = make(map[int]int64)
	return true
}

// CloseIdle - закрывает раунды, где ничего не происходило дольше roundIdle,
// и молча завершает игры, которые никто не продолжил ещё сутки.
func (gm *GameManager) CloseIdle(now time.Time, roundIdle time.Duration) []ExpiredRound {
	gm.mu.Lock()
	chatIDs := make([]int64, 0, len(gm.actors))
	for id := range gm.actors {
		chatIDs = append(chatIDs, id)
	}
	gm.mu.Unlock()

	var expired []ExpiredRound
	for _, chatID := range chatIDs {
		if round, ok := gm.closeIdleChat(chatID, now, roundIdle); ok {
			expired = append(expired, round)
		}
	}
	return expired
}

func (gm *GameManager) closeIdleChat(chatID int64, now time.Time, roundIdle time.Duration) (ExpiredRound, bool) {
	var (
		round       = ExpiredRound{ChatID: chatID}
		roundClosed bool
		sessionID   int64
		voteScores  []PlayerScore
		voteUsers   []int64
		record      *RoundRecord
		summary     *GameSummary
	)

	// Всё в очереди чата: если ведущий в этот момент нажал кнопку, тишина уже прервана
	err := gm.Do(chatID, func(a *chatActor) error {
		s := a.session
		if s == nil {
			return nil
		}

		idle := now.Sub(s.LastActivity)
		if idle < roundIdle {
			return nil
		}

		if s.FSM.Current() == VoteState {
			voteScores, voteUsers = s.RoundScore(), s.GetPlayersIDs()
		}
		// Раунд закончился, когда все замолчали, а не сейчас
		rec := s.roundRecord(RoundExpired, s.LastActivity)
		if s.closeIdleRound() {
			record = rec
			roundClosed = true
			round.Scores = s.TotalScore()
			round.Cleanup = s.popMsgIDs()
			return nil
		}

		if idle >= roundIdle+gameIdleExtra {
			sessionID = s.SessionID
			summary = s.summary()
			a.session = nil
		}
		return nil
	})

	if err != nil {
		return round, false
	}

	gm.saveRound(record)
	gm.gameOver(summary)
	if sessionID != 0 {
		dbCtx, cancel := gm.dbCtx()
		gm.stats.FinishSessionRecord(dbCtx, sessionID)
		cancel()
	}
	if voteUsers != nil {
		dbCtx, cancel := gm.dbCtx()
		gm.stats.UsersVotesStatsUpdate(dbCtx, voteScores, voteUsers)
		cancel()
	}
	return round, roundClosed
}

// RunIdleCloser - раз в минуту закрывает заброшенные раунды, пока жив ctx
func (gm *GameManager) RunIdleCloser(ctx context.Context, roundIdle time.Duration, onExpired func(ExpiredRound)) {
	t := time.NewTicker(idleCheckEvery)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for _, round := range gm.CloseIdle(time.Now(), roundIdle) {
				onExpired(round)
			}
		}
	}
}
