package feedback

import (
	"sync"
	"time"
)

const (
	maxPerWindow = 3         // столько отзывов можно отправить
	window       = time.Hour // за это время
)

// FeedbackManager - кто сейчас пишет отзыв и сколько отзывов уже отправил
type FeedbackManager struct {
	mu         sync.Mutex
	waiting    map[int64]time.Time   // до какого времени ждём текст
	sent       map[int64][]time.Time // когда отправлены последние отзывы
	timeoutDur time.Duration
	now        func() time.Time
}

func NewFeedbackManager(timeout time.Duration) *FeedbackManager {
	return &FeedbackManager{
		waiting:    make(map[int64]time.Time),
		sent:       make(map[int64][]time.Time),
		timeoutDur: timeout,
		now:        time.Now,
	}
}

// StartFeedback - начинает ждать текст отзыва. false, если отзывов уже слишком много.
func (fm *FeedbackManager) StartFeedback(userID int64) bool {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	now := fm.now()
	fm.forgetOld(now)

	if len(fm.sent[userID]) >= maxPerWindow {
		return false
	}
	fm.waiting[userID] = now.Add(fm.timeoutDur)
	return true
}

func (fm *FeedbackManager) CancelFeedback(userID int64) {
	fm.mu.Lock()
	defer fm.mu.Unlock()
	delete(fm.waiting, userID)
}

// AcceptFeedback - true, если от пользователя ждали отзыв. Один /feedback - один отзыв.
func (fm *FeedbackManager) AcceptFeedback(userID int64) bool {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	now := fm.now()
	until, ok := fm.waiting[userID]
	delete(fm.waiting, userID)
	if !ok || now.After(until) {
		return false
	}
	fm.sent[userID] = append(fm.sent[userID], now)
	return true
}

func (fm *FeedbackManager) forgetOld(now time.Time) {
	for id, until := range fm.waiting {
		if now.After(until) {
			delete(fm.waiting, id)
		}
	}
	for id, times := range fm.sent {
		for len(times) > 0 && now.Sub(times[0]) >= window {
			times = times[1:]
		}
		if len(times) == 0 {
			delete(fm.sent, id)
		} else {
			fm.sent[id] = times
		}
	}
}
