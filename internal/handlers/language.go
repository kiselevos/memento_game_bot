package handlers

import (
	"errors"
	"log/slog"

	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

type LanguageHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service

	GameHandlers *GameHandlers
}

func NewLanguageHandlers(bot botinterface.BotInterface, gm *game.GameManager, langs *chatlang.Service) *LanguageHandlers {
	return &LanguageHandlers{
		Bot:         bot,
		GameManager: gm,
		Langs:       langs,
	}
}

func (lh *LanguageHandlers) Register() {
	lh.Bot.Handle("/language", lh.HandleLanguage)
	lh.Bot.Handle(&telebot.InlineButton{Unique: uniqSetLang}, lh.HandleSetLang)
}

// HandleLanguage - выбор языка чата
func (lh *LanguageHandlers) HandleLanguage(c telebot.Context) error {
	lang := chatLang(lh.Langs, c)
	return c.Send(i18n.T(lang).LanguagePrompt, langKeyboard(langKindPrompt, lang))
}

// HandleSetLang - нажатие на кнопку языка. Data: "<где показан выбор>|<язык>".
func (lh *LanguageHandlers) HandleSetLang(c telebot.Context) error {
	args := c.Args()
	if len(args) != 2 {
		_ = c.Respond()
		return nil
	}

	kind := args[0]
	lang, ok := i18n.Parse(args[1])
	if !ok {
		_ = c.Respond()
		return nil
	}

	chatID := c.Chat().ID
	log := slog.Default().With("chat_id", chatID, "user_id", c.Sender().ID, "action", "set_lang", "lang", lang)

	if !lh.canChangeLang(c) {
		_ = c.Respond(&telebot.CallbackResponse{Text: msgs(lh.Langs, c).OnlyHostOrAdminLanguage})
		return nil
	}

	if err := lh.Langs.Set(chatID, lang); err != nil {
		log.Warn("save chat lang failed", "err", err)
	}

	m := i18n.T(lang)

	// Игра ещё не дошла до первого раунда - меняем и задания, иначе они сменятся со следующей игры
	sw, err := lh.GameManager.SwitchTaskLang(chatID, lang)
	switch {
	case errors.Is(err, game.ErrNoSession):
	case err != nil:
		log.Warn("switch task lang failed", "err", err)
	case sw.Reloaded:
		lh.replaceIntro(chatID, m, sw)
	}

	text := m.LanguageChanged
	if sw.NextGame {
		text += "\n" + m.LanguageNextGame
	}

	_ = c.Respond(&telebot.CallbackResponse{Text: text})

	// Ошибки Edit не важны: например, язык выбрали тот же и текст не изменился
	switch kind {
	case langKindGroup:
		_ = c.Edit(m.WelcomeGroupMessage, htmlOpts, langKeyboard(kind, lang))
	case langKindPrivate:
		_ = c.Edit(m.WelcomeSingleMessage, htmlOpts, lh.GameHandlers.privateKeyboard(m, lang))
	default:
		_ = c.Edit(text)
	}

	return nil
}

// canChangeLang - в личке и вне игры может любой, во время игры - ведущий или админ чата
func (lh *LanguageHandlers) canChangeLang(c telebot.Context) bool {
	if c.Chat().Type == telebot.ChatPrivate {
		return true
	}

	var isHost bool
	err := lh.GameManager.DoWithSession(c.Chat().ID, func(s *game.GameSession) error {
		isHost = s.Host.ID == c.Sender().ID
		return nil
	})
	if errors.Is(err, game.ErrNoSession) || isHost {
		return true
	}

	isAdmin, err := middleware.IsChatAdmin(c, lh.Bot)
	if err != nil {
		slog.Default().Warn("cannot check chat admin", "chat_id", c.Chat().ID, "user_id", c.Sender().ID, "err", err)
	}
	return isAdmin
}

// replaceIntro - заменяем «Новая игра начата» на сообщение на новом языке
func (lh *LanguageHandlers) replaceIntro(chatID int64, m *i18n.Messages, sw game.TaskLangSwitch) {
	if sw.FallbackUsed {
		lh.GameHandlers.notifyDBFallback(chatID, sw.Host.ID, "switch_lang")
	}

	if sw.IntroMsgID != 0 {
		_ = lh.Bot.Delete(&telebot.Message{ID: sw.IntroMsgID, Chat: &telebot.Chat{ID: chatID}})
	}

	if err := lh.GameHandlers.sendIntro(chatID, m, sw.Host); err != nil {
		slog.Default().Warn("resend intro failed", "chat_id", chatID, "err", err)
	}
}
