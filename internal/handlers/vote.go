package handlers

import (
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"

	"github.com/kiselevos/memento_game_bot/internal/bot"
	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

type VoteHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service
}

func NewVoteHandlers(bot botinterface.BotInterface, gm *game.GameManager, langs *chatlang.Service) *VoteHandlers {
	return &VoteHandlers{
		Bot:         bot,
		GameManager: gm,
		Langs:       langs,
	}
}

func (vh *VoteHandlers) Register() {

	onlyHost := middleware.OnlyHost(vh.GameManager, vh.Langs)

	vh.Bot.Handle("/vote", vh.StartVote, onlyHost)
	vh.Bot.Handle("/finishvote", vh.HandleFinishVote, onlyHost)

	vh.Bot.Handle(&telebot.InlineButton{Unique: uniqStartVote}, vh.StartVote, onlyHost)
	vh.Bot.Handle(&telebot.InlineButton{Unique: uniqFinishVote}, vh.HandleFinishVote, onlyHost)

	// Обработчик для голосования
	vh.Bot.Handle(&telebot.InlineButton{Unique: uniqVote}, vh.HandleVoteCallback)
}

func (vh *VoteHandlers) StartVote(c telebot.Context) error {

	chatID := c.Chat().ID
	m := msgs(vh.Langs, c)

	if c.Callback() != nil {
		_ = c.Respond() // иначе кнопка долго показывает загрузку
	}

	photos, err := vh.GameManager.StartVoting(chatID, c.Sender().ID)
	if err != nil {
		switch {
		case errors.Is(err, game.ErrNoSession):
			return c.Send(m.GameNotStarted)

		case errors.Is(err, game.ErrNoPhotosToVote):
			return c.Send(m.NotEnoughPhoto, htmlOpts)

		case errors.Is(err, game.ErrVoteInProgress):
			return c.Send(m.VotingAlready)

		case errors.Is(err, game.ErrWrongState):
			return c.Send(m.RoundNotActive)

		case errors.Is(err, game.ErrOnlyHost):
			if c.Callback() != nil {
				_ = c.Respond(&telebot.CallbackResponse{
					Text: m.OnlyHostRules,
				})
				return nil
			}
			return c.Reply(m.OnlyHostRules)

		default:
			_ = c.Send(m.ErrorMessagesForUser)
			return err
		}
	}

	// Голосование началось - подпись и кнопка под последним фото больше не нужны
	if last := vh.GameManager.TakeLastPhotoMsg(chatID); last.ID != 0 {
		_, _ = vh.Bot.Edit(&telebot.Message{ID: last.ID, Chat: c.Chat()}, last.Text, htmlOpts)
	}

	// Повторяем задание: к этому времени оно уже далеко вверху
	text := m.VotingStartedMessage
	task := vh.GameManager.CurrentTaskText(chatID)
	if task != "" {
		text += "\n\n<b>" + html.EscapeString(task) + "</b>"
	}

	// Пока ждём Telegram, ведущий может закончить голосование - тогда остальное не отправляем
	w := waitOpts{actual: func() bool { return vh.GameManager.IsTaskIn(chatID, game.VoteState, task) }}

	// Одно неотправленное сообщение не прерывает голосование: без кнопки завершения раунд застрянет
	var failed []error

	msg, err := sendWait(vh.Bot, chatID, w, text, htmlOpts)
	if errors.Is(err, errOutdated) {
		return nil
	}
	if err != nil {
		failed = append(failed, fmt.Errorf("send voting title: %w", err))
	}
	if err == nil && msg != nil {
		vh.GameManager.SaveSystemMsgID(chatID, msg.ID)
	}

	for _, p := range photos {
		markup := keyboard([]telebot.InlineButton{voteBtn(m, p.Num)})

		msg, err := sendWait(vh.Bot, chatID, w,
			&telebot.Photo{File: telebot.File{FileID: p.PhotoID}},
			&telebot.SendOptions{ReplyMarkup: markup},
		)
		if errors.Is(err, errOutdated) {
			return nil
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("send vote photo %d: %w", p.Num, err))
			continue
		}

		if msg != nil {
			// сохраняем msg.ID в session
			_ = vh.GameManager.SaveVotePhotoMsgID(chatID, p.Num, msg.ID)
		}
	}

	msg, err = sendWait(vh.Bot, chatID, w, m.VotingHint, htmlOpts, keyboard([]telebot.InlineButton{finishVoteBtn(m)}))
	if errors.Is(err, errOutdated) {
		return nil
	}
	if err != nil {
		failed = append(failed, fmt.Errorf("send finish button: %w", err))
	}

	if err == nil && msg != nil {
		vh.GameManager.SetVoteMsgID(chatID, msg.ID)
		vh.refreshVoters(chatID, m) // пока отправляли фото, кто-то мог уже проголосовать
	}
	return errors.Join(failed...)
}

func (vh *VoteHandlers) HandleVoteCallback(c telebot.Context) error {
	chatID := c.Chat().ID
	voter := game.GetUserFromTelebot(c.Sender())

	cb := c.Callback()
	if cb == nil {
		return nil
	}

	m := msgs(vh.Langs, c)

	photoNum, err := strconv.Atoi(cb.Data)
	if err != nil {
		_ = c.Respond(&telebot.CallbackResponse{Text: m.ErrorMessagesForUser})
		return nil
	}

	result, err := vh.GameManager.RegisterVote(chatID, &voter, photoNum)
	if err != nil {
		slog.Default().Warn("register vote failed", "chat_id", chatID, "user_id", voter.ID, "photo_num", photoNum, "err", err)
		_ = c.Respond(&telebot.CallbackResponse{Text: m.ErrorMessagesForUser})
		return nil
	}

	if result.Outcome != game.VoteAccepted {
		_ = c.Respond(&telebot.CallbackResponse{Text: voteOutcomeText(m, result.Outcome)})
		return nil
	}

	_ = c.Respond(&telebot.CallbackResponse{Text: m.VotedReceived})

	vh.refreshVoters(chatID, m)
	return nil
}

// refreshVoters - обновляет список проголосовавших в сообщении с кнопкой завершения
func (vh *VoteHandlers) refreshVoters(chatID int64, m *i18n.Messages) {
	vh.GameManager.UpdateVoteMsg(chatID, func(msgID int, voters []string) {
		for i, name := range voters {
			voters[i] = m.Name(name)
		}
		text := fmt.Sprintf(m.VotersList, strings.Join(voters, ", ")) + "\n\n" + m.VotingHint
		_, _ = vh.Bot.Edit(&telebot.Message{ID: msgID, Chat: &telebot.Chat{ID: chatID}}, text,
			htmlOpts, keyboard([]telebot.InlineButton{finishVoteBtn(m)}))
	})
}

// voteOutcomeText - ответ на кнопку голосования, если голос не принят
func voteOutcomeText(m *i18n.Messages, outcome game.VoteOutcome) string {
	switch outcome {
	case game.VoteNotActive:
		return m.VotedNotActive
	case game.VoteAlready:
		return m.VotedAlready
	case game.VoteForSelf:
		return m.VotedForSelf
	case game.VoteNoSession:
		return m.GameNotStarted
	default:
		return m.ErrorMessagesForUser
	}
}

func (vh *VoteHandlers) HandleFinishVote(c telebot.Context) error {
	if c.Callback() != nil {
		_ = c.Respond()
		_ = c.Delete() // удаляем кнопку завершения голосования
	}

	chatID := c.Chat().ID
	m := msgs(vh.Langs, c)

	scores, err := vh.GameManager.FinishVoting(chatID, c.Sender().ID)
	if err != nil {
		switch {
		case errors.Is(err, game.ErrNoSession):
			return c.Send(m.GameNotStarted)

		case errors.Is(err, game.ErrWrongState):
			return c.Send(m.VotedNotActive)

		case errors.Is(err, game.ErrOnlyHost):
			if c.Callback() != nil {
				_ = c.Respond(&telebot.CallbackResponse{
					Text: m.OnlyHostRules,
				})
				return nil
			}
			return c.Reply(m.OnlyHostRules)

		default:
			_ = c.Send(m.ErrorMessagesForUser)
			return err
		}
	}

	return vh.publishRoundResults(chatID, m, scores, keyboard([]telebot.InlineButton{startRoundBtn(m)}), waitOpts{})
}

// publishRoundResults - чистит сообщения раунда и публикует итоги голосования.
// markup может быть nil, если кнопки под итогами не нужны.
func (vh *VoteHandlers) publishRoundResults(chatID int64, m *i18n.Messages, scores []game.PlayerScore, markup *telebot.ReplyMarkup, w waitOpts) error {
	// CleanUP systemd message
	cleanID, err := vh.GameManager.PopMsgIDs(chatID)
	if err == nil {
		vh.cleanupRoundArtifacts(chatID, cleanID)
	}

	result := m.EmptyVotedResult
	if scores != nil {
		result = bot.RenderScore(m, m.RoundScoreTitle, scores, true)
	}

	if vh.Bot == nil {
		return nil
	}

	opts := []interface{}{htmlOpts}
	if markup != nil {
		opts = append(opts, markup)
	}
	if _, err := sendWait(vh.Bot, chatID, w, result, opts...); err != nil {
		return fmt.Errorf("send round results: %w", err)
	}
	return nil
}

func (vh *VoteHandlers) cleanupRoundArtifacts(chatID int64, cleanID game.CleanupIDs) {
	if vh.Bot == nil {
		return
	}

	empty := &telebot.ReplyMarkup{}

	// 1) Убираем inline-кнопки с фото (EditReplyMarkup)
	for _, id := range cleanID.VotePhotoMsgIDs {
		m := &telebot.Message{
			ID:   id,
			Chat: &telebot.Chat{ID: chatID},
		}

		vh.Bot.EditReplyMarkup(m, empty)
	}

	// 2) Удаляем системные сообщения (Delete)
	for _, id := range cleanID.SystemMsgIDs {
		m := &telebot.Message{
			ID:   id,
			Chat: &telebot.Chat{ID: chatID},
		}

		vh.Bot.Delete(m)
	}
}

// NotifyRoundExpired - раунд закрылся сам: убираем его кнопки и без звука присылаем счёт.
// Собранные, но не показанные фото никто не увидит.
func (vh *VoteHandlers) NotifyRoundExpired(round game.ExpiredRound) {
	vh.cleanupRoundArtifacts(round.ChatID, round.Cleanup)

	m := i18n.T(vh.Langs.Get(round.ChatID, ""))

	text := m.RoundExpired
	if len(round.Scores) > 0 {
		text += "\n\n" + bot.RenderScore(m, m.GameScoreTitle, round.Scores, false)
	}

	_, err := vh.Bot.Send(&telebot.Chat{ID: round.ChatID}, text, &telebot.SendOptions{
		ParseMode:           telebot.ModeHTML,
		DisableNotification: true,
		ReplyMarkup:         keyboard([]telebot.InlineButton{startRoundBtn(m), endGameBtn(m)}),
	})
	if err != nil {
		slog.Default().Warn("round expired message not sent", "chat_id", round.ChatID, "err", err)
	}
}
