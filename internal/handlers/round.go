package handlers

import (
	"errors"
	"fmt"
	"html"
	"log/slog"

	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"

	"gopkg.in/telebot.v3"
)

type RoundHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service

	GameHandlers *GameHandlers
	VoteHandlers *VoteHandlers
}

func NewRoundHandlers(bot botinterface.BotInterface, gm *game.GameManager, langs *chatlang.Service) *RoundHandlers {
	return &RoundHandlers{
		Bot:         bot,
		GameManager: gm,
		Langs:       langs,
	}
}

func (rh *RoundHandlers) Register() {

	rh.Bot.Handle(&telebot.InlineButton{Unique: uniqStartRound}, rh.HandleStartRound, middleware.OnlyHost(rh.GameManager, rh.Langs))
	rh.Bot.Handle(&telebot.InlineButton{Unique: uniqChangeTask}, rh.HandleChangeTask, middleware.OnlyHost(rh.GameManager, rh.Langs))
	rh.Bot.Handle("/newround", rh.HandleStartRound, middleware.OnlyHost(rh.GameManager, rh.Langs))
}

// HandleChangeTask - кнопка смены задания. Если фото уже прислали или идёт голосование,
// ничего не меняем: иначе случайное нажатие стёрло бы раунд.
func (rh *RoundHandlers) HandleChangeTask(c telebot.Context) error {
	if rh.GameManager.CanChangeTask(c.Chat().ID) {
		return rh.HandleStartRound(c)
	}

	_ = c.Respond(&telebot.CallbackResponse{Text: msgs(rh.Langs, c).ChangeTaskLate})
	_, _ = rh.Bot.EditReplyMarkup(c.Message(), &telebot.ReplyMarkup{})
	return nil
}

func (rh *RoundHandlers) HandleStartRound(c telebot.Context) error {

	chatID := c.Chat().ID
	m := msgs(rh.Langs, c)

	log := slog.Default().With(
		"chat_id", chatID,
		"user_id", c.Sender().ID,
		"action", "start_round",
		"is_callback", c.Callback() != nil,
	)

	if c.Callback() != nil {
		_ = c.Respond()

		empty := &telebot.ReplyMarkup{}
		if _, err := rh.Bot.EditReplyMarkup(c.Message(), empty); err != nil {
			log.Warn("cannot remove keyboard", "err", err)
		}
	}

	markup := keyboard([]telebot.InlineButton{startGameBtn(m)})

	// Если идёт голосование - завершаем его и показываем итоги, чтобы не терять очки
	scores, finished, err := rh.GameManager.FinishVotingIfActive(chatID, c.Sender().ID)
	if err != nil && !errors.Is(err, game.ErrNoSession) {
		log.Warn("auto finish voting failed", "err", err)
	}
	if finished {
		rh.VoteHandlers.publishRoundResults(chatID, m, scores, nil)
	}

	// Сообщения прошлого раунда убираем после отправки нового задания, чтобы не задерживать игру
	if old, err := rh.GameManager.PopMsgIDs(chatID); err == nil {
		defer rh.VoteHandlers.cleanupRoundArtifacts(chatID, old)
	}

	round, task, err := rh.GameManager.StartNewRound(chatID, c.Sender().ID)
	if err != nil {
		switch {
		case errors.Is(err, game.ErrNoSession):
			return c.Send(m.GameNotStarted, htmlOpts, markup)

		case errors.Is(err, game.ErrNoTasksLeft):
			_ = c.Send(m.TheEndMessages, htmlOpts)
			return rh.GameHandlers.HandleEndGame(c)

		case errors.Is(err, game.ErrWrongState):
			return c.Send(m.FinishVoteFirst, htmlOpts)

		case errors.Is(err, game.ErrOnlyHost):
			if c.Callback() != nil {
				_ = c.Respond(&telebot.CallbackResponse{
					Text: m.OnlyHostRules,
				})
				return nil
			}
			return c.Reply(m.OnlyHostRules)

		default:
			log.Error("failed to start new round", "err", err)
			_ = c.Send(m.ErrorMessagesForUser, htmlOpts)

			return err
		}
	}

	roundMsg := fmt.Sprintf(m.RoundStartedMessage, round)
	text := roundMsg + "\n<b>" + html.EscapeString(task) + "</b>"

	msg, err := rh.Bot.Send(c.Chat(), text, htmlOpts, keyboard([]telebot.InlineButton{changeTaskBtn(m)}))
	if err != nil {
		return err
	}
	if msg != nil && !rh.GameManager.SetTaskMsgID(chatID, msg.ID) {
		_, _ = rh.Bot.EditReplyMarkup(msg, &telebot.ReplyMarkup{})
	}
	return nil
}
