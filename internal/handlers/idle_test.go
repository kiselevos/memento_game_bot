package handlers

import (
	"strings"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

type sentBot struct {
	botinterface.BotInterface
	texts   []string
	opts    []*telebot.SendOptions
	deleted int
}

func (b *sentBot) Send(_ telebot.Recipient, what interface{}, options ...interface{}) (*telebot.Message, error) {
	b.texts = append(b.texts, what.(string))
	b.opts = append(b.opts, options[0].(*telebot.SendOptions))
	return &telebot.Message{}, nil
}

func (b *sentBot) Delete(telebot.Editable) error {
	b.deleted++
	return nil
}

func TestNotifyRoundExpired(t *testing.T) {
	langs := chatlang.New(nil)
	_ = langs.Set(-1, i18n.RU)
	b := &sentBot{}
	vh := NewVoteHandlers(b, nil, langs)

	vh.NotifyRoundExpired(game.ExpiredRound{
		ChatID:  -1,
		Scores:  []game.PlayerScore{{UserName: "Аня", Value: 5}},
		Cleanup: game.CleanupIDs{SystemMsgIDs: []int{1, 2}},
	})
	vh.NotifyRoundExpired(game.ExpiredRound{ChatID: -1})

	want := "🌙 По истечении времени раунд был закрыт.\n\n🏆 Текущий результат игры:\n\n1. Аня - 5 🔥"
	if got := strings.TrimSpace(b.texts[0]); got != want {
		t.Errorf("text:\n%s\nwant:\n%s", got, want)
	}
	if b.texts[1] != i18n.T(i18n.RU).RoundExpired {
		t.Errorf("empty score must not be shown: %q", b.texts[1])
	}
	if !b.opts[0].DisableNotification {
		t.Error("message must be silent")
	}
	if row := b.opts[0].ReplyMarkup.InlineKeyboard[0]; len(row) != 2 || row[0].Unique != uniqStartRound || row[1].Unique != uniqEndGame {
		t.Errorf("unexpected buttons: %+v", row)
	}
	if b.deleted != 2 {
		t.Errorf("deleted=%d, want 2", b.deleted)
	}
}
