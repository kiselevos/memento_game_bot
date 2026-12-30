package handlers

import (
	"errors"
	"log/slog"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"

	"gopkg.in/telebot.v3"
)

const (
	floodRetries = 3               // столько раз повторяем отправку после ошибки 429
	floodMaxWait = 2 * time.Minute // дольше не ждём, сразу возвращаем ошибку
)

// floodSleep - ожидание перед повтором, в тестах подменяется
var floodSleep = time.Sleep

// errOutdated - пока ждали Telegram, игра ушла дальше и сообщение уже не нужно
var errOutdated = errors.New("message is outdated")

// waitOpts - что делать, если Telegram просит подождать. Оба поля можно не задавать.
type waitOpts struct {
	actual func() bool              // нужно ли ещё сообщение после ожидания
	onWait func(wait time.Duration) // вызывается перед каждым ожиданием
}

// sendWait - отправляет сообщение, а при ошибке 429 ждёт, сколько просит Telegram, и повторяет.
// Нельзя вызывать в очереди чата: на время ожидания встанет вся игра.
func sendWait(bot botinterface.BotInterface, chatID int64, w waitOpts, what interface{}, opts ...interface{}) (*telebot.Message, error) {
	for try := 0; ; try++ {
		msg, err := bot.Send(&telebot.Chat{ID: chatID}, what, opts...)

		var flood telebot.FloodError
		if !errors.As(err, &flood) {
			return msg, err
		}

		// Секунда запаса: Telegram округляет время
		wait := time.Duration(flood.RetryAfter+1) * time.Second
		if try == floodRetries || wait > floodMaxWait {
			return nil, err
		}

		slog.Default().Warn("telegram flood limit, waiting", "chat_id", chatID, "wait", wait.String(), "try", try+1)
		if w.onWait != nil {
			w.onWait(wait)
		}
		floodSleep(wait)

		if w.actual != nil && !w.actual() {
			return nil, errOutdated
		}
	}
}
