package handlers

import (
	"context"
	"errors"
	"html"
	"strings"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// chatBot - запоминает, как сейчас выглядит каждое сообщение в чате
type chatBot struct {
	botinterface.BotInterface
	texts   map[int]string
	buttons map[int]bool

	fail     int // столько следующих отправок вернут failWith
	failWith error
}

func (b *chatBot) set(id int, what interface{}, options []interface{}) {
	text, ok := what.(string)
	if !ok {
		text = "[photo]"
	}
	b.texts[id], b.buttons[id] = text, false
	for _, o := range options {
		switch o := o.(type) {
		case *telebot.ReplyMarkup:
			b.buttons[id] = true
		case *telebot.SendOptions:
			b.buttons[id] = b.buttons[id] || o.ReplyMarkup != nil
		}
	}
}

func (b *chatBot) Send(_ telebot.Recipient, what interface{}, options ...interface{}) (*telebot.Message, error) {
	if b.fail > 0 {
		b.fail--
		return nil, b.failWith
	}
	id := len(b.texts) + 1
	b.set(id, what, options)
	return &telebot.Message{ID: id}, nil
}

func (b *chatBot) Edit(msg telebot.Editable, what interface{}, options ...interface{}) (*telebot.Message, error) {
	m := msg.(*telebot.Message)
	b.set(m.ID, what, options)
	return m, nil
}

func (b *chatBot) EditReplyMarkup(msg telebot.Editable, _ *telebot.ReplyMarkup) (*telebot.Message, error) {
	m := msg.(*telebot.Message)
	b.buttons[m.ID] = false
	return m, nil
}

func (b *chatBot) Delete(telebot.Editable) error { return nil }

// table - игра в чате -1 с ведущим 1, открытым раундом и отправленным заданием (сообщение 1)
type table struct {
	t   *testing.T
	gm  *game.GameManager
	bot *chatBot
	tb  *telebot.Bot
	ph  *PhotoHandlers
	rh  *RoundHandlers
	vh  *VoteHandlers
}

func newTable(t *testing.T) *table {
	t.Helper()
	gm := game.NewGameManager(context.Background(), nil, nil)
	if _, err := gm.StartNewGameSession(-1, game.User{ID: 1}, i18n.RU); err != nil {
		t.Fatal(err)
	}
	langs := chatlang.New(nil)
	_ = langs.Set(-1, i18n.RU)
	b := &chatBot{texts: map[int]string{}, buttons: map[int]bool{}}
	tb, err := telebot.NewBot(telebot.Settings{Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	tbl := &table{t: t, gm: gm, bot: b, tb: tb,
		ph: NewPhotoHandlers(b, gm, langs), rh: NewRoundHandlers(b, gm, langs), vh: NewVoteHandlers(b, gm, langs)}
	tbl.rh.VoteHandlers = tbl.vh
	tbl.must(tbl.rh.HandleStartRound(tbl.msg(1, &telebot.Message{})))
	return tbl
}

func (x *table) must(err error) {
	x.t.Helper()
	if err != nil {
		x.t.Fatal(err)
	}
}

func (x *table) msg(user int64, m *telebot.Message) telebot.Context {
	names := map[int64]string{1: "Олег", 2: "Аня", 3: "Макс"}
	m.Chat = &telebot.Chat{ID: -1}
	m.Sender = &telebot.User{ID: user, FirstName: names[user]}
	return x.tb.NewContext(telebot.Update{Message: m})
}

func (x *table) photo(user int64, file, album string, msgID int) {
	x.t.Helper()
	x.must(x.ph.TakeUserPhoto(x.msg(user, &telebot.Message{
		ID: msgID, AlbumID: album, Photo: &telebot.Photo{File: telebot.File{FileID: file}},
	})))
}

func (x *table) check(id int, text string, button bool) {
	x.t.Helper()
	if x.bot.texts[id] != text {
		x.t.Errorf("message %d: %q, want %q", id, x.bot.texts[id], text)
	}
	if x.bot.buttons[id] != button {
		x.t.Errorf("message %d: button=%v, want %v", id, x.bot.buttons[id], button)
	}
}

func TestRound_ButtonsAndVoters(t *testing.T) {
	x := newTable(t)
	task := x.bot.texts[1]
	x.check(1, task, true)

	for id := int64(1); id <= 3; id++ {
		x.photo(id, "f", "", 100+int(id))
	}
	x.check(1, task, false) // фото пришли - задание кнопкой не сменить
	if x.gm.CanChangeTask(-1) {
		t.Error("stale change-task button must not drop photos")
	}
	x.check(2, "<b>Олег</b>, <b>✅ Фото принято!</b>", false)
	x.check(3, "<b>Аня</b>, <b>✅ Фото принято!</b>", false)
	x.check(4, "<b>Макс</b>, <b>✅ Фото принято!</b>\nЖдём остальных - или запускайте голосование.", true)

	x.must(x.vh.StartVote(x.msg(1, &telebot.Message{})))
	x.check(4, "<b>Макс</b>, <b>✅ Фото принято!</b>", false)
	if text := x.bot.texts[5]; !strings.HasSuffix(text, "<b>"+html.EscapeString(x.gm.CurrentTaskText(-1))+"</b>") {
		t.Errorf("voting must repeat the task: %q", text)
	}

	// 6-8 - фото, 9 - подсказка с кнопкой завершения
	hint := i18n.T(i18n.RU).VotingHint
	x.check(9, hint, true)
	for voter := int64(1); voter <= 2; voter++ {
		for num := 1; num <= 3; num++ { // за себя нельзя, поэтому пробуем по очереди
			if res, _ := x.gm.RegisterVote(-1, &game.User{ID: voter}, num); res.Outcome == game.VoteAccepted {
				break
			}
		}
		x.vh.refreshVoters(-1, i18n.T(i18n.RU))
	}
	x.check(9, "🗳 Проголосовали: Олег, Аня\n\n"+hint, true)
	if len(x.bot.texts) != 9 {
		t.Errorf("votes must not add messages, got %d", len(x.bot.texts))
	}

	if _, err := x.gm.StartVoting(-1, 1); !errors.Is(err, game.ErrVoteInProgress) {
		t.Errorf("second /vote: %v", err)
	}
}

func TestAlbum_OneReplyAndLastPhotoWins(t *testing.T) {
	x := newTable(t)
	// Части альбома обрабатываются параллельно и могут прийти не по порядку
	x.photo(2, "first", "alb", 201)
	x.photo(2, "third", "alb", 203)
	x.photo(2, "second", "alb", 202)

	if len(x.bot.texts) != 2 {
		t.Fatalf("album must get one reply, messages: %v", x.bot.texts)
	}
	if !strings.Contains(x.bot.texts[2], i18n.T(i18n.RU).PhotoAlbum) {
		t.Errorf("no album note: %q", x.bot.texts[2])
	}
	photos, err := x.gm.StartVoting(-1, 1)
	if err != nil || len(photos) != 1 || photos[0].PhotoID != "third" {
		t.Fatalf("want the last photo, got %+v, %v", photos, err)
	}
}

func TestPhotoAsFile_HintOncePerRound(t *testing.T) {
	x := newTable(t)
	send := func(mime string) {
		x.must(x.ph.HintPhotoAsFile(x.msg(2, &telebot.Message{Document: &telebot.Document{MIME: mime}})))
	}
	send("application/pdf")
	if len(x.bot.texts) != 1 {
		t.Fatal("other files are none of our business")
	}
	send("image/png")
	send("image/png")
	if len(x.bot.texts) != 2 || x.bot.texts[2] != i18n.T(i18n.RU).PhotoAsFile {
		t.Fatalf("want one hint, got %v", x.bot.texts)
	}
}

func TestReplacePhotoMsg_LateReplies(t *testing.T) {
	x := newTable(t)
	_, _ = x.gm.ReplacePhotoMsg(-1, game.PhotoMsg{ID: 11})
	if old, _ := x.gm.ReplacePhotoMsg(-1, game.PhotoMsg{ID: 10}); old.ID != 10 {
		t.Errorf("message 10 is higher in the chat, must be shortened, got %+v", old)
	}

	x.photo(2, "f", "", 100)
	if _, err := x.gm.StartVoting(-1, 1); err != nil {
		t.Fatal(err)
	}
	if old, _ := x.gm.ReplacePhotoMsg(-1, game.PhotoMsg{ID: 99}); old.ID != 99 {
		t.Errorf("voting has started, button must go away, got %+v", old)
	}
}
