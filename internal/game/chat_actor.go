package game

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/kiselevos/memento_game_bot/internal/logging"
)

type chatActor struct {
	chatID  int64
	inbox   chan actorMsg
	session *GameSession
	pending int // сколько вызовов ждут ответа, под GameManager.mu
}

type actorMsg struct {
	fn    func(a *chatActor) error
	reply chan error
}

func newChatActor(chatID int64) *chatActor {
	a := &chatActor{
		chatID: chatID,
		inbox:  make(chan actorMsg, 64),
	}
	go func() {
		for m := range a.inbox {
			m.reply <- a.run(m.fn)
		}
	}()
	return a
}

// run - выполняет fn, превращая панику в ошибку, чтобы не уронить весь бот.
func (a *chatActor) run(fn func(a *chatActor) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Default().Error("panic in chat actor",
				"chat_id", a.chatID,
				"panic", r,
				"stack", string(debug.Stack()),
			)
			logging.Notify(slog.LevelError, "panic in chat actor", "chat_id", a.chatID, "panic", r)
			err = fmt.Errorf("%w: panic: %v", ErrInvariantViolation, r)
		}
	}()
	return fn(a)
}
