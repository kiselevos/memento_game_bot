package middleware

import (
	"testing"
	"time"

	"gopkg.in/telebot.v3"
)

func TestLimiter_BurstRefillAndUsersAreIndependent(t *testing.T) {
	now := time.Now()
	l := NewLimiter()
	l.now = func() time.Time { return now }

	for i := 0; i < limitBurst; i++ {
		if !l.Allow(1) {
			t.Fatalf("action %d must pass", i+1)
		}
	}
	if l.Allow(1) {
		t.Fatal("burst exceeded, must be limited")
	}
	if !l.Allow(2) {
		t.Fatal("other user must not suffer")
	}

	now = now.Add(limitRefill)
	if !l.Allow(1) || l.Allow(1) {
		t.Fatal("exactly one action must be refilled")
	}

	now = now.Add(limitCleanup + time.Second)
	l.Allow(3)
	if len(l.users) != 1 {
		t.Fatalf("silent users must be forgotten, left %d", len(l.users))
	}
}

func TestLimiter_MiddlewareSkipsPhotosAndText(t *testing.T) {
	l := NewLimiter()
	calls := 0
	h := l.Middleware(func(telebot.Context) error { calls++; return nil })
	b, err := telebot.NewBot(telebot.Settings{Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	send := func(m *telebot.Message) {
		m.Sender = &telebot.User{ID: 1}
		_ = h(b.NewContext(telebot.Update{Message: m}))
	}

	for i := 0; i < 30; i++ {
		send(&telebot.Message{Photo: &telebot.Photo{}})
		send(&telebot.Message{Text: "привет"})
	}
	if calls != 60 {
		t.Fatalf("photos and text must pass, got %d of 60", calls)
	}

	calls = 0
	for i := 0; i < 30; i++ {
		send(&telebot.Message{Text: "/score"})
	}
	if calls != limitBurst {
		t.Fatalf("commands passed=%d, want %d", calls, limitBurst)
	}
}

func TestRecover(t *testing.T) {
	err := Recover(func(telebot.Context) error { panic("boom") })(nil)
	if err == nil {
		t.Fatal("panic must become an error")
	}
}
