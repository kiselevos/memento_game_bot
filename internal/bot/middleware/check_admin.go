package middleware

import (
	"fmt"
	"log/slog"

	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

func OnlyHost(gm *game.GameManager, langs *chatlang.Service) func(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(c telebot.Context) error {

			chat := c.Chat()
			user := c.Sender()

			log := slog.Default().With(
				"chat_id", chat.ID,
				"user_id", user.ID,
				"action", "only_host",
			)

			var (
				isHost   bool
				hostName string
			)

			// Пропускаем приватные чаты
			if chat.Type == telebot.ChatPrivate {
				return next(c)
			}

			m := i18n.T(langs.Get(chat.ID, user.LanguageCode))

			err := gm.DoWithSession(chat.ID, func(s *game.GameSession) error {
				isHost = s.Host.ID == user.ID
				hostName = s.Host.FirstName
				return nil
			})

			if err != nil {

				log.Debug("rejected: game not started but try to start", "err", err)

				if c.Callback() != nil {
					_ = c.Respond(&telebot.CallbackResponse{
						Text: m.GameNotStarted,
					})
					return nil
				}
				return c.Reply(m.GameNotStarted, &telebot.SendOptions{ParseMode: telebot.ModeHTML})
			}

			if isHost {
				return next(c)
			}

			log.Debug("rejected: not a host")

			text := fmt.Sprintf(m.OnlyHostRulesWithName, hostName)

			if c.Callback() != nil {
				_ = c.Respond(&telebot.CallbackResponse{
					Text: text,
				})
				return nil
			}

			// На всякий случай, хотя в основном inline
			return c.Reply(text)
		}
	}
}
