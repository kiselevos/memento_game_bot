package chatlang

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

type fakeStore struct {
	mu     sync.Mutex
	langs  map[int64]string
	getErr error
	gets   int
}

func (f *fakeStore) GetLang(ctx context.Context, chatID int64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gets++
	if f.getErr != nil {
		return "", f.getErr
	}
	return f.langs[chatID], nil
}

func (f *fakeStore) SetLang(ctx context.Context, chatID int64, lang string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.langs[chatID] = lang
	return nil
}

func TestService_DetectsOnceAndKeepsChatLang(t *testing.T) {
	store := &fakeStore{langs: map[int64]string{}}
	s := New(store)

	// Первым написал человек с русским Telegram - чат русский
	if got := s.Get(-1, "ru"); got != i18n.RU {
		t.Fatalf("first Get=%q, want ru", got)
	}
	if store.langs[-1] != "ru" {
		t.Fatalf("detected lang not saved: %q", store.langs[-1])
	}

	// Дальше пишет человек с английским Telegram - язык чата не меняется
	if got := s.Get(-1, "en"); got != i18n.RU {
		t.Fatalf("second Get=%q, want ru (chat lang must be stable)", got)
	}
	if store.gets != 1 {
		t.Fatalf("store gets=%d, want 1 (second read must hit cache)", store.gets)
	}
}

func TestService_UsesSavedLang(t *testing.T) {
	store := &fakeStore{langs: map[int64]string{-1: "en"}}
	s := New(store)

	if got := s.Get(-1, "ru"); got != i18n.EN {
		t.Fatalf("Get=%q, want saved en", got)
	}
}

func TestService_SetOverrides(t *testing.T) {
	store := &fakeStore{langs: map[int64]string{}}
	s := New(store)

	_ = s.Get(-1, "en")
	if err := s.Set(-1, i18n.RU); err != nil {
		t.Fatalf("Set error: %v", err)
	}
	if got := s.Get(-1, "en"); got != i18n.RU {
		t.Fatalf("Get after Set=%q, want ru", got)
	}
	if store.langs[-1] != "ru" {
		t.Fatalf("stored=%q, want ru", store.langs[-1])
	}
}

func TestService_StoreErrorFallsBackWithoutCaching(t *testing.T) {
	store := &fakeStore{langs: map[int64]string{-1: "en"}, getErr: errors.New("db down")}
	s := New(store)

	if got := s.Get(-1, "ru"); got != i18n.RU {
		t.Fatalf("Get with db error=%q, want detected ru", got)
	}

	// БД поднялась - читаем сохранённый язык
	store.getErr = nil
	if got := s.Get(-1, "ru"); got != i18n.EN {
		t.Fatalf("Get after db recovery=%q, want saved en", got)
	}
}
