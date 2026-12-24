package chatlang

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

// maxCached - сколько чатов держим в памяти
const maxCached = 10_000

// Store - хранилище языка чатов (БД)
type Store interface {
	GetLang(ctx context.Context, chatID int64) (string, error)
	SetLang(ctx context.Context, chatID int64, lang string) error
}

// Service - язык каждого чата: кеш в памяти поверх Store.
// Язык привязан к чату, а не к человеку: одна группа играет на русском, другая на английском.
type Service struct {
	store Store

	mu    sync.RWMutex
	cache map[int64]i18n.Lang
}

// New - store может быть nil, тогда язык живёт только в памяти
func New(store Store) *Service {
	return &Service{
		store: store,
		cache: make(map[int64]i18n.Lang),
	}
}

// Get - язык чата. Если чат ещё не выбирал язык, он определяется по Telegram
// того, кто написал первым, и запоминается, чтобы язык группы не скакал от игрока к игроку.
func (s *Service) Get(chatID int64, tgLangCode string) i18n.Lang {
	s.mu.RLock()
	lang, ok := s.cache[chatID]
	s.mu.RUnlock()
	if ok {
		return lang
	}

	log := slog.Default().With("component", "chatlang", "chat_id", chatID)

	if s.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		raw, err := s.store.GetLang(ctx, chatID)
		cancel()

		if err != nil {
			// БД недоступна - отвечаем по Telegram, но не кешируем, чтобы прочитать сохранённый язык позже
			log.Warn("get chat lang failed", "err", err)
			return i18n.Detect(tgLangCode)
		}

		if l, ok := i18n.Parse(raw); ok {
			s.remember(chatID, l)
			return l
		}
	}

	lang = i18n.Detect(tgLangCode)
	if err := s.Set(chatID, lang); err != nil {
		log.Warn("save detected chat lang failed", "err", err)
	}
	return lang
}

// Set - сохраняет язык чата. В памяти язык меняется даже при ошибке БД.
func (s *Service) Set(chatID int64, lang i18n.Lang) error {
	s.remember(chatID, lang)

	if s.store == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.store.SetLang(ctx, chatID, string(lang))
}

func (s *Service) remember(chatID int64, lang i18n.Lang) {
	s.mu.Lock()
	// Язык есть в БД, поэтому разросшийся кеш можно просто начать заново
	if s.store != nil && len(s.cache) >= maxCached {
		s.cache = make(map[int64]i18n.Lang)
	}
	s.cache[chatID] = lang
	s.mu.Unlock()
}
