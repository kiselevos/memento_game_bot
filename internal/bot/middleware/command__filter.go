package middleware

import (
	"github.com/kiselevos/memento_game_bot/internal/botinterface"

	"gopkg.in/telebot.v3"
)

func PrivateOnly(bot botinterface.BotInterface) func(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(c telebot.Context) error {
			chat := c.Chat()

			// Пропускаем приватные чаты
			if chat.Type == telebot.ChatPrivate {
				return next(c)
			}
			return nil
		}
	}
}
