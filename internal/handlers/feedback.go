package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/feedback"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/repositories"

	"gopkg.in/telebot.v3"
)

// maxAdminFeedback - сколько символов отзыва пересылаем админу
const maxAdminFeedback = 1900

type FeedbackHandlers struct {
	Bot             botinterface.BotInterface
	FeedbackManager *feedback.FeedbackManager
	AdminsID        []int64
	BotUsername     string
	feedbackRepo    *repositories.FeedbackRepo
	Langs           *chatlang.Service
}

func NewFeedbackHandler(
	bot botinterface.BotInterface,
	fm *feedback.FeedbackManager,
	adminsID []int64,
	botName string,
	fr *repositories.FeedbackRepo,
	langs *chatlang.Service,
) *FeedbackHandlers {
	return &FeedbackHandlers{
		Bot:             bot,
		FeedbackManager: fm,
		AdminsID:        adminsID,
		BotUsername:     botName,
		feedbackRepo:    fr,
		Langs:           langs,
	}
}

// feedbackBtn - ссылка в личку с ботом
func (fh *FeedbackHandlers) feedbackBtn(m *i18n.Messages) telebot.InlineButton {
	return telebot.InlineButton{
		Text: m.BtnFeedback,
		URL:  fmt.Sprintf("https://t.me/%s?start=feedback", fh.BotUsername),
	}
}

func (fh *FeedbackHandlers) Register() {
	fh.Bot.Handle("/feedback", fh.HandleStartFeedback)

	fh.Bot.Handle(telebot.OnText, fh.HandleFeedbackText)

	fh.Bot.Handle(&telebot.InlineButton{Unique: uniqCancelFeedback}, fh.HandleCancelFeedback)
}

func (fh *FeedbackHandlers) HandleStartFeedback(c telebot.Context) error {

	if c.Chat().Type == telebot.ChatPrivate {
		return fh.SendFeedbackInstructions(c)
	}

	m := msgs(fh.Langs, c)

	return c.Send(m.StartFeedbackMessage, htmlOpts, keyboard([]telebot.InlineButton{fh.feedbackBtn(m)}))
}

func (fh *FeedbackHandlers) SendFeedbackInstructions(c telebot.Context) error {

	userID := c.Sender().ID

	m := msgs(fh.Langs, c)

	if !fh.FeedbackManager.StartFeedback(userID) {
		return c.Send(m.FeedbackLimit, htmlOpts)
	}

	return c.Send(m.AboutFeedback, htmlOpts, keyboard([]telebot.InlineButton{btn(uniqCancelFeedback, m.BtnCancelFeedback)}))
}

func (fh *FeedbackHandlers) HandleCancelFeedback(c telebot.Context) error {
	userID := c.Sender().ID
	m := msgs(fh.Langs, c)

	fh.FeedbackManager.CancelFeedback(userID)

	_ = c.Respond(&telebot.CallbackResponse{
		Text: m.FeedbackCancelledAlert,
	})

	return c.Edit(m.FeedbackCancelled)
}

func (fh *FeedbackHandlers) HandleFeedbackText(c telebot.Context) error {

	// Отзыв принимаем только в личке, иначе перехватим сообщение из группы
	if c.Chat().Type != telebot.ChatPrivate {
		return nil
	}

	userID := c.Sender().ID

	if !fh.FeedbackManager.AcceptFeedback(userID) {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Ответ юзеру с боагодарностью за feedback
	_ = c.Send(msgs(fh.Langs, c).ThanksFeedbackMessage, htmlOpts)

	msg := strings.TrimSpace(c.Text())
	if msg != "" {
		_ = fh.feedbackRepo.Create(ctx, userID, c.Sender().Username, c.Sender().FirstName, msg)
	}

	// У Telegram предел 4096 символов на сообщение. Полный текст отзыва есть в БД.
	if r := []rune(msg); len(r) > maxAdminFeedback {
		msg = string(r[:maxAdminFeedback]) + "…"
	}

	for _, adminID := range fh.AdminsID {
		adminMsg := fmt.Sprintf("📬 Новый отзыв от @%s (%d):\n\n%s", c.Sender().Username, userID, msg)
		_, _ = fh.Bot.Send(&telebot.User{ID: adminID}, adminMsg)
	}

	return nil
}
