package handlers

import (
	"strings"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// joinCtx - обновление о правах бота, запоминает ответ
type joinCtx struct {
	telebot.Context
	sent   string
	markup *telebot.ReplyMarkup
}

func (c *joinCtx) Send(what interface{}, opts ...interface{}) error {
	c.sent = what.(string)
	c.markup = opts[len(opts)-1].(*telebot.ReplyMarkup)
	return nil
}

func TestHandleMembership(t *testing.T) {
	member := func(role telebot.MemberStatus, canDelete bool) *telebot.ChatMember {
		return &telebot.ChatMember{Role: role, Rights: telebot.Rights{CanDeleteMessages: canDelete}}
	}
	left, plain := member(telebot.Left, false), member(telebot.Member, false)
	weak, admin := member(telebot.Administrator, false), member(telebot.Administrator, true)
	ru := i18n.T(i18n.RU)

	cases := []struct {
		name     string
		chat     telebot.ChatType
		old, new *telebot.ChatMember
		want     string
	}{
		{"added without rights", telebot.ChatGroup, left, plain, ru.BotIsNotAdmin},
		{"added as admin", telebot.ChatSuperGroup, left, admin, ru.BotReady},
		{"promoted later", telebot.ChatSuperGroup, plain, admin, ru.BotReady},
		{"admin without delete right", telebot.ChatSuperGroup, plain, weak, ru.BotIsNotAdmin},
		{"other rights changed", telebot.ChatSuperGroup, admin, admin, ""},
		{"removed", telebot.ChatSuperGroup, admin, left, ""},
		{"private chat", telebot.ChatPrivate, left, plain, ""},
		{"channel", telebot.ChatChannel, left, admin, ""},
	}

	langs := chatlang.New(nil)
	_ = langs.Set(-1, i18n.RU)
	gh := NewGameHandlers(nil, nil, &telebot.User{Username: "test_bot"}, langs)
	tb, err := telebot.NewBot(telebot.Settings{Offline: true})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &joinCtx{Context: tb.NewContext(telebot.Update{MyChatMember: &telebot.ChatMemberUpdate{
				Chat: &telebot.Chat{ID: -1, Type: tc.chat}, Sender: &telebot.User{ID: 1},
				OldChatMember: tc.old, NewChatMember: tc.new,
			}})}
			if err := gh.HandleMembership(c); err != nil {
				t.Fatal(err)
			}
			if c.sent != tc.want {
				t.Fatalf("sent %q, want %q", c.sent, tc.want)
			}
			if tc.want == ru.BotIsNotAdmin && !strings.HasSuffix(c.markup.InlineKeyboard[0][0].URL, "test_bot?startgroup=add&admin=delete_messages") {
				t.Fatalf("bad link: %+v", c.markup.InlineKeyboard)
			}
		})
	}
}
