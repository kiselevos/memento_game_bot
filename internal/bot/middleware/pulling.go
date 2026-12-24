package middleware

import (
	"time"

	"gopkg.in/telebot.v3"
)

// DropOldMessages - Мидлварь для обработки longpoolinga
func DropOldMessages(maxAge time.Duration) *telebot.MiddlewarePoller {
	return telebot.NewMiddlewarePoller(
		&telebot.LongPoller{Timeout: 10 * time.Second},
		func(u *telebot.Update) bool {
			if u.Message != nil && time.Since(u.Message.Time()) > maxAge {
				return false
			}
			// После простоя не пишем в группы, куда бота добавили давно
			if u.MyChatMember != nil && time.Since(time.Unix(u.MyChatMember.Unixtime, 0)) > maxAge {
				return false
			}
			return true
		})
}
