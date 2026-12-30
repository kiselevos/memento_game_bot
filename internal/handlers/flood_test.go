package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"

	"gopkg.in/telebot.v3"
)

// floodError - настоящая ошибка 429: собрать её вручную нельзя, поля telebot закрыты
func floodError(t *testing.T, seconds int) error {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after %d","parameters":{"retry_after":%d}}`, seconds, seconds)
	}))
	defer srv.Close()

	b, err := telebot.NewBot(telebot.Settings{Offline: true, URL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.Raw("sendMessage", nil)
	if !errors.As(err, &telebot.FloodError{}) {
		t.Fatalf("want FloodError, got %v", err)
	}
	return err
}

// onSleep - вместо ожидания выполняет fn, возвращает список ожиданий
func onSleep(t *testing.T, fn func()) *[]time.Duration {
	t.Helper()
	var waits []time.Duration
	old := floodSleep
	floodSleep = func(d time.Duration) {
		waits = append(waits, d)
		if fn != nil {
			fn()
		}
	}
	t.Cleanup(func() { floodSleep = old })
	return &waits
}

// pressCtx - нажатие на кнопку, запоминает подсказки
type pressCtx struct {
	telebot.Context
	popups []string
}

func (c *pressCtx) Respond(resp ...*telebot.CallbackResponse) error {
	text := ""
	if len(resp) > 0 {
		text = resp[0].Text
	}
	c.popups = append(c.popups, text)
	return nil
}

func (x *table) press(msgID int) *pressCtx {
	return &pressCtx{Context: x.tb.NewContext(telebot.Update{Callback: &telebot.Callback{
		Sender:  &telebot.User{ID: 1, FirstName: "Олег"},
		Message: &telebot.Message{ID: msgID, Chat: &telebot.Chat{ID: -1}},
	}})}
}

func (x *table) flood(times, seconds int) {
	x.t.Helper()
	x.bot.fail, x.bot.failWith = times, floodError(x.t, seconds)
}

func TestChangeTask_FloodKeepsSameTask(t *testing.T) {
	x := newTable(t)
	x.flood(1, 27)

	var pending string
	var again []*pressCtx
	waits := onSleep(t, func() {
		pending = x.gm.CurrentTaskText(-1)
		for range 5 { // ведущий нажимает снова и снова
			p := x.press(1)
			x.must(x.rh.HandleChangeTask(p))
			again = append(again, p)
		}
	})

	first := x.press(1)
	x.must(x.rh.HandleChangeTask(first))

	if len(*waits) != 1 || (*waits)[0] != 28*time.Second {
		t.Errorf("waits: %v", *waits)
	}
	if got := x.gm.CurrentTaskText(-1); got != pending {
		t.Errorf("repeated presses burned the task: %q -> %q", pending, got)
	}
	if len(x.bot.texts) != 2 || !strings.Contains(x.bot.texts[2], pending) || !x.bot.buttons[2] {
		t.Errorf("the pending task must arrive once with its button: %v", x.bot.texts)
	}

	want := fmt.Sprintf(i18n.T(i18n.RU).TaskDelayed, 28)
	for i, p := range append(again, first) {
		if len(p.popups) != 1 || p.popups[0] != want {
			t.Errorf("press %d: popups %q, want %q", i, p.popups, want)
		}
	}

	// После отправки кнопка снова работает и подсказки уже нет
	next := x.press(2)
	x.must(x.rh.HandleChangeTask(next))
	if len(x.bot.texts) != 3 || len(next.popups) != 1 || next.popups[0] != "" {
		t.Errorf("button must work again: %v, popups %q", x.bot.texts, next.popups)
	}
}

func TestStartRound_GameEndedWhileWaiting(t *testing.T) {
	x := newTable(t)
	x.flood(1, 5)
	onSleep(t, func() { x.must(x.gm.EndGame(-1, 1)) })

	x.must(x.rh.HandleChangeTask(x.press(1)))
	if len(x.bot.texts) != 1 {
		t.Errorf("task must not arrive after the game: %v", x.bot.texts)
	}
}

func TestStartRound_GivesUp(t *testing.T) {
	for _, tc := range []struct {
		name           string
		seconds, waits int
	}{
		{"still limited", 5, floodRetries},
		{"too long", 3600, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newTable(t)
			x.flood(100, tc.seconds)
			waits := onSleep(t, nil)

			if err := x.rh.HandleChangeTask(x.press(1)); !errors.As(err, &telebot.FloodError{}) {
				t.Errorf("admin must be notified, got %v", err)
			}
			if len(*waits) != tc.waits {
				t.Errorf("waits: %v, want %d", *waits, tc.waits)
			}

			x.bot.fail = 0
			x.must(x.rh.HandleChangeTask(x.press(1)))
			if len(x.bot.texts) != 2 {
				t.Error("chat must not stay blocked after a failure")
			}
		})
	}
}

func TestVote_FloodAndBrokenPhoto(t *testing.T) {
	hint := i18n.T(i18n.RU).VotingHint

	t.Run("flood is waited out", func(t *testing.T) {
		x := newTable(t)
		x.photo(1, "a", "", 101)
		x.photo(2, "b", "", 102)
		x.flood(2, 10)
		waits := onSleep(t, nil)
		x.must(x.vh.StartVote(x.msg(1, &telebot.Message{})))
		if len(*waits) != 2 {
			t.Errorf("waits: %v", *waits)
		}
		x.check(7, hint, true) // 4 - заголовок, 5-6 - фото
	})

	t.Run("failed message does not stop voting", func(t *testing.T) {
		x := newTable(t)
		x.photo(1, "a", "", 101)
		x.photo(2, "b", "", 102)
		x.bot.fail, x.bot.failWith = 2, errors.New("broken") // заголовок и первое фото
		if err := x.vh.StartVote(x.msg(1, &telebot.Message{})); err == nil {
			t.Error("error must reach the admin")
		}
		x.check(4, "[photo]", true)
		x.check(5, hint, true)
	})

	t.Run("voting finished while waiting", func(t *testing.T) {
		x := newTable(t)
		x.photo(1, "a", "", 101)
		x.flood(1, 10)
		onSleep(t, func() { _, _ = x.gm.FinishVoting(-1, 1) })
		x.must(x.vh.StartVote(x.msg(1, &telebot.Message{})))
		if len(x.bot.texts) != 2 {
			t.Errorf("nothing must be sent after voting: %v", x.bot.texts)
		}
	})
}

func TestFinishVote_ResultsAreRetried(t *testing.T) {
	x := newTable(t)
	x.photo(1, "a", "", 101)
	x.must(x.vh.StartVote(x.msg(1, &telebot.Message{})))
	before := len(x.bot.texts)

	x.flood(1, 10)
	waits := onSleep(t, nil)
	x.must(x.vh.HandleFinishVote(x.msg(1, &telebot.Message{})))
	if len(*waits) != 1 || len(x.bot.texts) != before+1 {
		t.Errorf("results must arrive after the wait: waits %v, messages %v", *waits, x.bot.texts)
	}
}
