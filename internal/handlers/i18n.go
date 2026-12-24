package handlers

import (
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// Unique inline-кнопок. Тексты кнопок собираются на языке чата при каждой отправке,
// а обработчики регистрируются по Unique.
const (
	uniqStartGame      = "start_game"
	uniqConfirmRestart = "confirm_new_game"
	uniqCancelRestart  = "cancel_new_game"
	uniqStartRound     = "start_round"
	uniqChangeTask     = "change_task"
	uniqStartVote      = "start_vote"
	uniqFinishVote     = "finish_vote"
	uniqVote           = "vote"
	uniqEndGame        = "end_game"
	uniqCancelFeedback = "cancel_feedback"
	uniqSetLang        = "set_lang"
)

// Где показан выбор языка - от этого зависит, как перерисовать сообщение
const (
	langKindGroup   = "group"   // приветствие группы
	langKindPrivate = "private" // приветствие в личке
	langKindPrompt  = "prompt"  // команда /language
)

var htmlOpts = &telebot.SendOptions{ParseMode: telebot.ModeHTML}

// chatLang - язык чата (при первом обращении определяется по Telegram отправителя)
func chatLang(langs *chatlang.Service, c telebot.Context) i18n.Lang {
	code := ""
	if s := c.Sender(); s != nil {
		code = s.LanguageCode
	}
	return langs.Get(c.Chat().ID, code)
}

// msgs - тексты на языке чата
func msgs(langs *chatlang.Service, c telebot.Context) *i18n.Messages {
	return i18n.T(chatLang(langs, c))
}

func btn(unique, text string) telebot.InlineButton {
	return telebot.InlineButton{Unique: unique, Text: text}
}

func keyboard(rows ...[]telebot.InlineButton) *telebot.ReplyMarkup {
	return &telebot.ReplyMarkup{InlineKeyboard: rows}
}

func startGameBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqStartGame, m.BtnNewGame)
}

func startRoundBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqStartRound, m.BtnStartRound)
}

// changeTaskBtn - смена задания, действует, пока никто не прислал фото
func changeTaskBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqChangeTask, m.BtnChangeTask)
}

func startVoteBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqStartVote, m.BtnStartVote)
}

func finishVoteBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqFinishVote, m.BtnFinishVote)
}

func endGameBtn(m *i18n.Messages) telebot.InlineButton {
	return btn(uniqEndGame, m.BtnEndGame)
}

func voteBtn(m *i18n.Messages, photoNum int) telebot.InlineButton {
	b := btn(uniqVote, fmt.Sprintf(m.BtnVoteFor, photoNum))
	b.Data = fmt.Sprintf("%d", photoNum)
	return b
}

// langKeyboard - кнопки выбора языка, текущий отмечен галочкой
func langKeyboard(kind string, current i18n.Lang) *telebot.ReplyMarkup {
	row := make([]telebot.InlineButton, 0, len(i18n.Supported))
	for _, l := range i18n.Supported {
		text := i18n.T(l).LanguageName
		if l == current {
			text = "✅ " + text
		}
		b := btn(uniqSetLang, text)
		b.Data = kind + "|" + string(l)
		row = append(row, b)
	}
	return keyboard(row)
}
