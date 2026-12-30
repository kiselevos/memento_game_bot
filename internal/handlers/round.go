package handlers

import (
	"errors"
	"fmt"
	"html"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/logging"

	"gopkg.in/telebot.v3"
)

type RoundHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service

	GameHandlers *GameHandlers
	VoteHandlers *VoteHandlers

	sending sync.Map // чаты, куда прямо сейчас отправляется задание: chatID -> *taskSending
}

// taskSending - задание в пути. until - когда повторим отправку (UnixNano), 0 - ждать не просили.
type taskSending struct {
	until atomic.Int64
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

	// Ответить на нажатие можно один раз, поэтому ждём, не понадобится ли подсказка
	answered := false
	answer := func(text string) {
		if c.Callback() == nil || answered {
			return
		}
		answered = true
		if err := c.Respond(&telebot.CallbackResponse{Text: text}); err != nil && text != "" {
			log.Warn("cannot show popup", "err", err)
		}
	}
	defer answer("")

	// Задание ещё отправляется: повторное нажатие не должно сжечь следующее
	sending := &taskSending{}
	if v, busy := rh.sending.LoadOrStore(chatID, sending); busy {
		if until := v.(*taskSending).until.Load(); until != 0 {
			answer(taskDelayedText(m, time.Until(time.Unix(0, until))))
		}
		return nil
	}
	defer rh.sending.CompareAndDelete(chatID, sending)

	onWait := func(wait time.Duration) {
		sending.until.Store(time.Now().Add(wait).UnixNano())
		answer(taskDelayedText(m, wait))
	}

	empty := &telebot.ReplyMarkup{}
	staleButton := false
	if c.Callback() != nil {
		if _, err := rh.Bot.EditReplyMarkup(c.Message(), empty); err != nil {
			log.Warn("cannot remove keyboard", "err", err)

			// Из-за лимита кнопка осталась - уберём её, когда задание уйдёт
			if errors.As(err, &telebot.FloodError{}) {
				staleButton = true
			}
		}
	}

	markup := keyboard([]telebot.InlineButton{startGameBtn(m)})

	// Если идёт голосование - завершаем его и показываем итоги, чтобы не терять очки
	scores, finished, err := rh.GameManager.FinishVotingIfActive(chatID, c.Sender().ID)
	if err != nil && !errors.Is(err, game.ErrNoSession) {
		log.Warn("auto finish voting failed", "err", err)
	}
	if finished {
		if err := rh.VoteHandlers.publishRoundResults(chatID, m, scores, nil, waitOpts{onWait: onWait}); err != nil {
			log.Error("round results not sent", "err", err)
			logging.Notify(slog.LevelError, "round results not sent", "chat_id", chatID, "err", err)
		}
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
				answer(m.OnlyHostRules)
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

	w := waitOpts{
		actual: func() bool { return rh.GameManager.IsTaskIn(chatID, game.RoundStartState, task) },
		onWait: onWait,
	}
	msg, err := sendWait(rh.Bot, chatID, w, text, htmlOpts, keyboard([]telebot.InlineButton{changeTaskBtn(m)}))
	if errors.Is(err, errOutdated) {
		return nil // игру закончили или начали голосование, пока ждали
	}
	if err != nil {
		return err
	}
	answer("")
	if msg != nil && !rh.GameManager.SetTaskMsgID(chatID, msg.ID) {
		_, _ = rh.Bot.EditReplyMarkup(msg, &telebot.ReplyMarkup{})
	}

	// Дальше только уборка старых сообщений, кнопка под новым заданием уже должна работать
	rh.sending.CompareAndDelete(chatID, sending)
	if staleButton {
		_, _ = rh.Bot.EditReplyMarkup(c.Message(), empty)
	}
	return nil
}

func taskDelayedText(m *i18n.Messages, wait time.Duration) string {
	return fmt.Sprintf(m.TaskDelayed, max(1, int(math.Ceil(wait.Seconds()))))
}
