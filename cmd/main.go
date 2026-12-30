package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/bot/middleware"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/config"
	"github.com/kiselevos/memento_game_bot/internal/db"
	"github.com/kiselevos/memento_game_bot/internal/feedback"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/handlers"
	"github.com/kiselevos/memento_game_bot/internal/logging"
	"github.com/kiselevos/memento_game_bot/internal/repositories"

	tb "gopkg.in/telebot.v3"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conf, err := config.LoadConfig()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	log := logging.InitSlogLogger(conf.Logger, conf.TG.Token)

	database, err := db.NewDB(ctx, &conf.Db)
	if err != nil {
		log.Error("startup failed", "err", err)
		os.Exit(1)
	}

	log.Info("database connected")

	// Repository
	userRepo := repositories.NewUserRepo(database)
	sessionRepo := repositories.NewSessionRepo(database)
	taskRepo := repositories.NewTaskRepo(database)
	feedbackRepo := repositories.NewFeedbackRepo(database)
	chatRepo := repositories.NewChatRepo(database)
	statsRepo := repositories.NewStatsRepo(database)

	rec := repositories.NewRecorder(userRepo, taskRepo, sessionRepo, statsRepo)
	tasks := repositories.NewTaskStore(taskRepo)

	// Tg settings
	pref := tb.Settings{
		Token:  conf.TG.Token,
		Poller: middleware.DropOldMessages(conf.Bot.DropOldMessagesAfter),
		OnError: func(err error, c tb.Context) {
			l := log.With("action", "telebot_error")

			if c != nil {
				if chat := c.Chat(); chat != nil {
					l = l.With("chat_id", chat.ID)
				}
				if s := c.Sender(); s != nil {
					l = l.With("user_id", s.ID)
				}
				if m := c.Message(); m != nil {
					l = l.With("msg_id", m.ID)
				}
			}

			l.Error("telebot handler failed", "err", redactToken(err, conf.TG.Token))

			logging.Notify(slog.LevelError, "telebot handler failed", "err", redactToken(err, conf.TG.Token))
		},
	}

	b, err := tb.NewBot(pref)
	if err != nil {
		log.Error("startup failed: create bot", "err", redactToken(err, conf.TG.Token))
		os.Exit(1)
	}

	n := logging.NewNotifier(b, conf.Admin.AdminsID)
	logging.SetNotifier(n)

	botInfo := b.Me

	gm := game.NewGameManager(ctx, rec, tasks)
	gm.OnGameOver = handlers.GameOverNotifier(b, conf.Admin.AdminsID)
	fm := feedback.NewFeedbackManager(conf.Bot.FeedbackTTL)
	langs := chatlang.New(chatRepo)

	// До регистрации обработчиков: Use действует только на то, что добавлено после него
	b.Use(middleware.Recover, middleware.NewLimiter().Middleware)

	h := handlers.NewHandlers(b, fm, feedbackRepo, conf.Admin.AdminsID, botInfo, gm, langs, chatRepo, statsRepo)
	h.RegisterAll()

	handlers.SetupBotProfile(b)

	go gm.RunIdleCloser(ctx, conf.Bot.RoundIdle, h.Vote.NotifyRoundExpired)

	log.Info("application starting")

	go func() {
		b.Start()
	}()

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	b.Stop()
	log.Info("bot stopped")

	dbClosed := make(chan struct{})
	go func() {
		defer close(dbClosed)
		if err := database.Close(); err != nil {
			log.Warn("database close failed", "err", err)
		} else {
			log.Info("database closed")
		}
	}()

	select {
	case <-dbClosed:
	case <-shutdownCtx.Done():
		log.Warn("shutdown timeout reached; forcing exit")
		os.Exit(1)
	}

	log.Info("shutdown completed")
}

// redactToken убирает токен бота из текста ошибки перед логированием.
func redactToken(err error, token string) string {
	if err == nil {
		return ""
	}
	if token == "" {
		return err.Error()
	}
	return strings.ReplaceAll(err.Error(), token, "<TOKEN>")
}
