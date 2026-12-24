package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"gopkg.in/telebot.v3"
)

const (
	limitBurst   = 10              // столько действий подряд можно сделать сразу
	limitRefill  = time.Second     // потом по одному в секунду
	limitCleanup = 5 * time.Minute // как часто забываем тех, кто давно молчит
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter - ограничивает частоту команд и нажатий на кнопки для каждого пользователя,
// чтобы один человек не занял весь лимит Telegram, общий для всех чатов.
type Limiter struct {
	mu        sync.Mutex
	users     map[int64]*bucket
	lastClean time.Time
	now       func() time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{users: make(map[int64]*bucket), now: time.Now}
}

func (l *Limiter) Allow(userID int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if now.Sub(l.lastClean) > limitCleanup {
		for id, b := range l.users {
			if now.Sub(b.last) > limitBurst*limitRefill {
				delete(l.users, id) // запас уже полный, помнить нечего
			}
		}
		l.lastClean = now
	}

	b, ok := l.users[userID]
	if !ok {
		b = &bucket{tokens: limitBurst, last: now}
		l.users[userID] = b
	}

	b.tokens = min(limitBurst, b.tokens+float64(now.Sub(b.last))/float64(limitRefill))
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Middleware - лишние команды и нажатия молча пропускает.
// Фото не ограничиваем: пропущенное фото осталось бы в чате с именем автора.
func (l *Limiter) Middleware(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(c telebot.Context) error {
		isCommand := c.Callback() != nil || strings.HasPrefix(c.Text(), "/")
		if isCommand && c.Sender() != nil && !l.Allow(c.Sender().ID) {
			slog.Default().Debug("rate limited", "user_id", c.Sender().ID)
			return nil
		}
		return next(c)
	}
}

// Recover - паника в обработчике превращается в ошибку, а не роняет бота для всех чатов
func Recover(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(c telebot.Context) (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Default().Error("panic in handler", "panic", r, "stack", string(debug.Stack()))
				err = fmt.Errorf("panic in handler: %v", r)
			}
		}()
		return next(c)
	}
}
