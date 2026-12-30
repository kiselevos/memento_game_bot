package handlers

import (
	"context"
	"strings"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/repositories"

	"gopkg.in/telebot.v3"
)

type replyCtx struct {
	telebot.Context
	sent []string
}

func (c *replyCtx) Send(what interface{}, _ ...interface{}) error {
	c.sent = append(c.sent, what.(string))
	return nil
}

func command(t *testing.T, chat *telebot.Chat, user int64, payload string) *replyCtx {
	t.Helper()
	tb, err := telebot.NewBot(telebot.Settings{Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	return &replyCtx{Context: tb.NewContext(telebot.Update{Message: &telebot.Message{
		Chat: chat, Sender: &telebot.User{ID: user}, Payload: payload,
	}})}
}

func TestStats_OnlyAdminInPrivate(t *testing.T) {
	sh := &StatsHandlers{AdminsID: []int64{1}, Summary: func(context.Context) (*repositories.Summary, error) {
		return &repositories.Summary{
			Games:    2,
			Langs:    []repositories.LangStat{{Lang: "ru", Games: 2}},
			Outcomes: map[game.RoundOutcome]int{game.RoundPlayed: 3},
			Sources:  []repositories.SourceStat{{People: 1}},
		}, nil
	}}
	private, group := &telebot.Chat{ID: 1, Type: telebot.ChatPrivate}, &telebot.Chat{ID: -1, Type: telebot.ChatGroup}

	for _, c := range []*replyCtx{command(t, private, 2, ""), command(t, group, 1, "")} {
		if err := sh.HandleStats(c); err != nil || len(c.sent) != 0 {
			t.Errorf("must stay silent: %v, %v", c.sent, err)
		}
	}

	c := command(t, private, 1, "")
	if err := sh.HandleStats(c); err != nil || len(c.sent) != 1 {
		t.Fatalf("admin must get stats: %v, %v", c.sent, err)
	}
	for _, want := range []string{"Игры с фото: 2", "На каком языке: ru - 2", "Сыграли до конца: 3", "без метки: в личке 1"} {
		if !strings.Contains(c.sent[0], want) {
			t.Errorf("no %q in:\n%s", want, c.sent[0])
		}
	}
}

type fakeSources map[int64]string

func (f fakeSources) SetSource(_ context.Context, chatID int64, source string) error {
	f[chatID] = source
	return nil
}
func (f fakeSources) InheritSource(_ context.Context, groupID, userID int64) error {
	f[groupID] = f[userID]
	return nil
}

func TestStart_SavesSource(t *testing.T) {
	src := fakeSources{}
	gh := NewGameHandlers(nil, nil, &telebot.User{Username: "test_bot"}, chatlang.New(nil))
	gh.Sources = src

	for id, payload := range map[int64]string{1: "site", 2: "", 3: "Bad label!", 4: strings.Repeat("a", 33)} {
		c := command(t, &telebot.Chat{ID: id, Type: telebot.ChatPrivate}, id, payload)
		if err := gh.Start(c); err != nil || len(c.sent) != 1 {
			t.Errorf("%q: welcome must be sent: %v, %v", payload, c.sent, err)
		}
	}
	if len(src) != 1 || src[1] != "site" {
		t.Errorf("sources: %v", src)
	}

	join := &joinCtx{Context: command(t, nil, 1, "").Bot().NewContext(telebot.Update{MyChatMember: &telebot.ChatMemberUpdate{
		Chat: &telebot.Chat{ID: -1, Type: telebot.ChatGroup}, Sender: &telebot.User{ID: 1},
		OldChatMember: &telebot.ChatMember{Role: telebot.Left}, NewChatMember: &telebot.ChatMember{Role: telebot.Member},
	}})}
	if err := gh.HandleMembership(join); err != nil || src[-1] != "site" {
		t.Errorf("group must inherit the source: %v, %v", src, err)
	}
}
