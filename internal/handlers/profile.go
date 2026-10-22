package handlers

import (
	"log/slog"

	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// SetupBotProfile - меню команд и описание бота на каждом языке.
// Telegram сам показывает версию на языке приложения пользователя,
// для остальных языков - версию без language_code (английскую).
func SetupBotProfile(b *telebot.Bot) {
	log := slog.Default().With("action", "setup_bot_profile")

	profiles := []struct {
		code string
		lang i18n.Lang
	}{
		{"", i18n.EN},
		{"ru", i18n.RU},
	}

	for _, p := range profiles {
		m := i18n.T(p.lang)

		cmds := []telebot.Command{
			{Text: "startgame", Description: m.CmdStartGame},
			{Text: "newround", Description: m.CmdNewRound},
			{Text: "vote", Description: m.CmdVote},
			{Text: "finishvote", Description: m.CmdFinishVote},
			{Text: "score", Description: m.CmdScore},
			{Text: "endgame", Description: m.CmdEndGame},
			{Text: "language", Description: m.CmdLanguage},
			{Text: "feedback", Description: m.CmdFeedback},
		}

		if err := b.SetCommands(cmds, p.code); err != nil {
			log.Warn("set commands failed", "lang", p.code, "err", err)
		}
		if err := b.SetMyDescription(m.BotDescription, p.code); err != nil {
			log.Warn("set description failed", "lang", p.code, "err", err)
		}
		if err := b.SetMyShortDescription(m.BotShortDescription, p.code); err != nil {
			log.Warn("set short description failed", "lang", p.code, "err", err)
		}
	}
}
