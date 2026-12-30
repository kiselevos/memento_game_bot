package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/kiselevos/memento_game_bot/internal/bot"
	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/logging"

	"gopkg.in/telebot.v3"
)

type GameHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	BotInfo     *telebot.User
	Langs       *chatlang.Service
	Sources     SourceStore // может быть nil

	FeedbackHandlers *FeedbackHandlers

	starting sync.Map // чаты, где прямо сейчас запускается игра
}

func NewGameHandlers(bot botinterface.BotInterface, gm *game.GameManager, botInfo *telebot.User, langs *chatlang.Service) *GameHandlers {
	return &GameHandlers{
		Bot:         bot,
		GameManager: gm,
		BotInfo:     botInfo,
		Langs:       langs,
	}
}

func (gh *GameHandlers) Register() {

	gh.Bot.Handle("/start", gh.Start, middleware.PrivateOnly(gh.Bot))
	gh.Bot.Handle("/startgame", gh.StartGame)
	gh.Bot.Handle(telebot.OnMyChatMember, gh.HandleMembership)
	gh.Bot.Handle("/endgame", gh.HandleEndGame, middleware.OnlyHost(gh.GameManager, gh.Langs))

	gh.Bot.Handle(&telebot.InlineButton{Unique: uniqEndGame}, gh.HandleEndGame, middleware.OnlyHost(gh.GameManager, gh.Langs))
	gh.Bot.Handle(&telebot.InlineButton{Unique: uniqStartGame}, gh.StartGame)
	gh.Bot.Handle(&telebot.InlineButton{Unique: uniqConfirmRestart}, gh.ConfirmNewGame)
	gh.Bot.Handle(&telebot.InlineButton{Unique: uniqCancelRestart}, gh.CancelRestart)

}

// Start - приветствие, или приветствие для фидбэка если переход по кнопке.
func (gh *GameHandlers) Start(c telebot.Context) error {
	args := c.Args()

	if len(args) > 0 && args[0] == "feedback" {
		return gh.FeedbackHandlers.SendFeedbackInstructions(c)
	}

	lang := chatLang(gh.Langs, c) // создаёт запись о чате, поэтому источник сохраняем после
	if len(args) > 0 {
		gh.saveSource(c.Chat().ID, args[0])
	}
	m := i18n.T(lang)
	return c.Send(m.WelcomeSingleMessage, htmlOpts, gh.privateKeyboard(m, lang))
}

// StartGame - работает из любого места, начинает новую сессию, заканчивая старую
func (gh *GameHandlers) StartGame(c telebot.Context) error {

	if c.Callback() != nil {
		_ = c.Respond()
	}

	m := msgs(gh.Langs, c)

	if err := middleware.CheckBotAdminRights(c, gh.BotInfo, gh.Bot); err != nil {
		switch {
		case errors.Is(err, middleware.ErrBotNotAdmin):
			return gh.askAdminRights(c, m)

		case errors.Is(err, middleware.ErrBotStatusUnavailable):
			_ = c.Send(m.ErrorMessagesForUser)
			return err

		default:
			_ = c.Send(m.ErrorMessagesForUser)
			return err
		}
	}

	chatID := c.Chat().ID
	user := game.GetUserFromTelebot(c.Sender())

	// Повторные /startgame, пока идёт приветствие, пропускаем
	if _, busy := gh.starting.LoadOrStore(chatID, true); busy {
		return nil
	}
	defer gh.starting.Delete(chatID)

	// Игра уже идёт - предлагаем перезапуск
	if gh.sessionExists(chatID) {
		return gh.sendRestartPrompt(c, chatID, m)
	}

	if gh.GameManager.CheckFirstGame(chatID) {
		if gh.Bot != nil {
			// Первая игра в чате: приветствие на угаданном языке и сразу выбор языка
			lang := chatLang(gh.Langs, c)
			gh.Bot.Send(&telebot.Chat{ID: chatID}, m.WelcomeGroupMessage, htmlOpts, langKeyboard(langKindGroup, lang))
			bot.WaitingAnimation(c, gh.Bot, 5, m.Preparing)
		}
	}

	// Язык могли сменить, пока шла анимация
	lang := chatLang(gh.Langs, c)
	m = i18n.T(lang)

	fallbackUsed, err := gh.GameManager.StartNewGameSession(chatID, user, lang)
	if err != nil {
		// Кто-то успел запустить игру раньше
		if errors.Is(err, game.ErrSessionExists) {
			return gh.sendRestartPrompt(c, chatID, m)
		}
		_ = c.Send(m.ErrorMessagesForUser, htmlOpts)
		return err
	}

	if fallbackUsed {
		gh.notifyDBFallback(chatID, user.ID, "start_game")
	}

	return gh.sendIntro(chatID, m, user)
}

// sendIntro - сообщение «Новая игра начата». Запоминаем его, чтобы заменить при смене языка.
func (gh *GameHandlers) sendIntro(chatID int64, m *i18n.Messages, host game.User) error {
	msg, err := gh.Bot.Send(&telebot.Chat{ID: chatID}, introText(m, host), htmlOpts, keyboard([]telebot.InlineButton{startRoundBtn(m)}))
	if err != nil {
		return err
	}
	if msg != nil {
		_ = gh.GameManager.SetIntroMsgID(chatID, msg.ID)
	}
	return nil
}

func introText(m *i18n.Messages, host game.User) string {
	return fmt.Sprintf(m.GameStartedWithHost, m.Name(game.DisplayNameHTML(&host)))
}

func (gh *GameHandlers) sessionExists(chatID int64) bool {
	err := gh.GameManager.DoWithSession(chatID, func(s *game.GameSession) error {
		return nil
	})
	return err == nil
}

// sendRestartPrompt - предложение перезапустить текущую игру
func (gh *GameHandlers) sendRestartPrompt(c telebot.Context, chatID int64, m *i18n.Messages) error {
	var hostName string
	_ = gh.GameManager.DoWithSession(chatID, func(s *game.GameSession) error {
		hostName = game.DisplayNameHTML(&s.Host)
		return nil
	})

	markup := keyboard([]telebot.InlineButton{
		btn(uniqConfirmRestart, m.BtnConfirmRestart),
		btn(uniqCancelRestart, m.BtnCancelRestart),
	})

	text := fmt.Sprintf(m.GameAlreadyExist, m.Name(hostName))

	return c.Send(text, htmlOpts, markup)
}

// Подтверждение при рестарте.
func (gh *GameHandlers) ConfirmNewGame(c telebot.Context) error {
	chatID := c.Chat().ID
	user := game.GetUserFromTelebot(c.Sender())
	lang := chatLang(gh.Langs, c)
	m := i18n.T(lang)

	fallbackUsed, err := gh.GameManager.RestartGameSession(chatID, user, lang, false)

	// Не ведущий - проверяем, админ ли он, чтобы чат не зависел от пропавшего ведущего
	if errors.Is(err, game.ErrOnlyHost) {
		isAdmin, adminErr := middleware.IsChatAdmin(c, gh.Bot)
		if adminErr != nil {
			slog.Default().Warn("cannot check chat admin", "chat_id", chatID, "user_id", user.ID, "err", adminErr)
		}
		if !isAdmin {
			_ = c.Respond(&telebot.CallbackResponse{Text: m.OnlyHostOrAdminRestart})
			return nil
		}
		fallbackUsed, err = gh.GameManager.RestartGameSession(chatID, user, lang, true)
	}

	if err != nil {
		_ = c.Respond()
		_ = c.Send(m.ErrorMessagesForUser, htmlOpts)
		return err // OnError -> Notify
	}

	_ = c.Respond(&telebot.CallbackResponse{Text: m.RestartGameMsg})

	if fallbackUsed {
		gh.notifyDBFallback(chatID, user.ID, "start_game")
	}

	if msg := c.Message(); msg != nil {
		_ = gh.GameManager.SetIntroMsgID(chatID, msg.ID)
	}

	return c.Edit(introText(m, user), htmlOpts, keyboard([]telebot.InlineButton{startRoundBtn(m)}))
}

// Отмена рестарта
func (gh *GameHandlers) CancelRestart(c telebot.Context) error {
	if c.Callback() != nil {
		m := msgs(gh.Langs, c)
		_ = c.Respond(&telebot.CallbackResponse{Text: m.CancelRestartMsg})
		_ = c.Edit(m.ContinueGameMsg)
		return nil
	}
	return nil
}

// HandleEndGame - завершение игры, подсчет результатов сесссии
func (gh *GameHandlers) HandleEndGame(c telebot.Context) error {
	chatID := c.Chat().ID
	m := msgs(gh.Langs, c)

	// Нажали «Завершить игру» под сообщением: кнопки больше не нужны
	if c.Callback() != nil {
		_ = c.Respond()
		_, _ = gh.Bot.EditReplyMarkup(c.Message(), &telebot.ReplyMarkup{})
	}

	markup := keyboard([]telebot.InlineButton{startGameBtn(m)})

	totalScore, err := gh.GameManager.GetTotalScore(chatID)

	if err != nil {
		return c.Send(m.GameNotStarted, htmlOpts, markup)
	}

	markup.InlineKeyboard = append(markup.InlineKeyboard, []telebot.InlineButton{gh.FeedbackHandlers.feedbackBtn(m)})

	result := bot.RenderScore(m, m.FinalScoreTitle, totalScore, false)

	err = gh.GameManager.EndGame(chatID, c.Sender().ID)
	if err != nil {
		switch {
		case errors.Is(err, game.ErrNoSession):
			return c.Send(m.GameNotStarted, htmlOpts, markup)

		default:
			_ = c.Send(result+"\n"+m.FinishGameMessage, htmlOpts, markup)
			return err
		}
	}

	return c.Send(result+"\n"+m.FinishGameMessage, htmlOpts, markup)
}

// Helper для логировани
func (gh *GameHandlers) notifyDBFallback(chatID int64, userID int64, action string) {
	slog.Default().Error("database unavailable, fallback tasks used",
		"chat_id", chatID,
		"user_id", userID,
		"action", action,
	)

	logging.Notify(slog.LevelError, "database unavailable, fallback tasks used",
		"chat_id", chatID,
		"user_id", userID,
		"action", action,
	)
}
