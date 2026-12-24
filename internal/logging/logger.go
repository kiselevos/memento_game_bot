package logging

import (
	"log/slog"
	"os"
	"strings"

	"github.com/kiselevos/memento_game_bot/internal/config"
)

// redactAttr - скрывает токен бота в любом поле лога: он есть в тексте сетевых ошибок Telegram
func redactAttr(token string) func([]string, slog.Attr) slog.Attr {
	return func(_ []string, a slog.Attr) slog.Attr {
		if token == "" {
			return a
		}
		switch a.Value.Kind() {
		case slog.KindString, slog.KindAny:
			if text := a.Value.String(); strings.Contains(text, token) {
				a.Value = slog.StringValue(strings.ReplaceAll(text, token, "<TOKEN>"))
			}
		}
		return a
	}
}

func InitSlogLogger(logCfg config.LogConfig, token string) *slog.Logger {

	var handler slog.Handler

	if logCfg.AppEnv == "prod" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:       logCfg.Level,
			ReplaceAttr: redactAttr(token),
		})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:       logCfg.Level,
			AddSource:   true,
			ReplaceAttr: redactAttr(token),
		})
	}

	logger := slog.New(handler).With(
		"service", "memento-bot",
		"env", logCfg.AppEnv,
	)

	slog.SetDefault(logger)
	return logger
}
