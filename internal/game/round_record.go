package game

import (
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

// RoundOutcome - чем закончился раунд
type RoundOutcome string

const (
	RoundPlayed  RoundOutcome = "played"  // дошли до итогов голосования
	RoundSkipped RoundOutcome = "skipped" // сменили задание, фото не было
	RoundDropped RoundOutcome = "dropped" // начали новый раунд, хотя фото уже были
	RoundEnded   RoundOutcome = "ended"   // закончили или перезапустили игру посреди раунда
	RoundExpired RoundOutcome = "expired" // все разошлись, раунд закрылся сам
)

// RoundRecord - раунд для статистики, без имён и фото
type RoundRecord struct {
	SessionID int64
	TaskID    int64 // 0 - задание не из БД
	Lang      i18n.Lang
	Outcome   RoundOutcome
	Photos    int
	Votes     int
	StartedAt time.Time
	EndedAt   time.Time
}

// roundRecord - итог текущего раунда. nil, если раунда нет или его некуда записать.
func (s *GameSession) roundRecord(outcome RoundOutcome, endedAt time.Time) *RoundRecord {
	if s.RoundStartedAt.IsZero() || s.SessionID == 0 || !isGroupChat(s.ChatID) {
		return nil
	}
	return &RoundRecord{
		SessionID: s.SessionID,
		TaskID:    s.CarrentTask.ID,
		Lang:      s.Lang,
		Outcome:   outcome,
		Photos:    len(s.UsersPhoto),
		Votes:     len(s.Votes),
		StartedAt: s.RoundStartedAt,
		EndedAt:   endedAt,
	}
}

// saveRound - запись в БД, вызывать вне очереди чата
func (gm *GameManager) saveRound(r *RoundRecord) {
	if r == nil {
		return
	}
	dbCtx, cancel := gm.dbCtx()
	defer cancel()
	gm.stats.RecordRound(dbCtx, *r)
}
