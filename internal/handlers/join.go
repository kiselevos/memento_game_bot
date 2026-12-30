package handlers

import (
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// HandleMembership - бота добавили в группу или изменили его права.
// Без права удалять сообщения играть нельзя, поэтому просим его сразу, а не при первом /startgame.
func (gh *GameHandlers) HandleMembership(c telebot.Context) error {
	upd := c.ChatMember()
	if upd == nil || upd.Chat == nil || upd.OldChatMember == nil || upd.NewChatMember == nil {
		return nil
	}
	if upd.Chat.Type != telebot.ChatGroup && upd.Chat.Type != telebot.ChatSuperGroup {
		return nil
	}

	before, now := upd.OldChatMember, upd.NewChatMember
	m := msgs(gh.Langs, c)
	if inGroup(now) && c.Sender() != nil {
		gh.inheritSource(upd.Chat.ID, c.Sender().ID)
	}

	switch {
	case canPlay(now):
		if canPlay(before) {
			return nil // поменяли другие права
		}
		return c.Send(m.BotReady, htmlOpts, keyboard([]telebot.InlineButton{startGameBtn(m)}))

	case now.Role == telebot.Member && !inGroup(before),
		now.Role == telebot.Administrator && before.Role != telebot.Administrator:
		return gh.askAdminRights(c, m)
	}
	return nil
}

// askAdminRights - объясняем, зачем боту права, и даём кнопку, которая откроет их настройку
func (gh *GameHandlers) askAdminRights(c telebot.Context, m *i18n.Messages) error {
	return c.Send(m.BotIsNotAdmin, htmlOpts, keyboard([]telebot.InlineButton{gh.addToGroupBtn(m.BtnGiveRights)}))
}

// addToGroupBtn - Telegram предложит выбрать группу и сразу подтвердить нужное боту право
func (gh *GameHandlers) addToGroupBtn(text string) telebot.InlineButton {
	return telebot.InlineButton{
		Text: text,
		URL:  fmt.Sprintf("https://t.me/%s?startgroup=add&admin=delete_messages", gh.BotInfo.Username),
	}
}

// privateKeyboard - под приветствием в личке: добавить в группу и выбор языка
func (gh *GameHandlers) privateKeyboard(m *i18n.Messages, lang i18n.Lang) *telebot.ReplyMarkup {
	markup := langKeyboard(langKindPrivate, lang)
	markup.InlineKeyboard = append([][]telebot.InlineButton{{gh.addToGroupBtn(m.BtnAddToGroup)}}, markup.InlineKeyboard...)
	return markup
}

func canPlay(cm *telebot.ChatMember) bool {
	return cm.Role == telebot.Administrator && cm.CanDeleteMessages
}

func inGroup(cm *telebot.ChatMember) bool {
	return cm.Role != telebot.Left && cm.Role != telebot.Kicked
}
