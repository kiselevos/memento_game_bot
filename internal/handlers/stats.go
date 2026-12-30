package handlers

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/repositories"

	"gopkg.in/telebot.v3"
)

// StatsHandlers - команда /stats: сводка для админа бота. В меню команд её нет.
type StatsHandlers struct {
	Bot      botinterface.BotInterface
	AdminsID []int64
	Summary  func(ctx context.Context) (*repositories.Summary, error)
}

func (sh *StatsHandlers) Register() {
	sh.Bot.Handle("/stats", sh.HandleStats)
}

// HandleStats - отвечает только админу бота и только в личке, остальным молчит
func (sh *StatsHandlers) HandleStats(c telebot.Context) error {
	if c.Chat().Type != telebot.ChatPrivate || !slices.Contains(sh.AdminsID, c.Sender().ID) {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s, err := sh.Summary(ctx)
	if err != nil {
		_ = c.Send("Не удалось собрать статистику, подробности в логах")
		return err
	}
	return c.Send(renderStats(s))
}

func renderStats(s *repositories.Summary) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }

	line("📊 Статистика")
	line("")
	line("👥 Группы")
	line("Добавили бота: %d", s.GroupsAdded)
	line("Начали игру: %d", s.GroupsStarted)
	line("Прислали фото: %d", s.GroupsPlayed)
	line("Играли в разные дни: %d", s.GroupsReturned)
	line("")
	line("🎲 Игры с фото: %d, за 7 дней: %d", s.Games, s.GamesWeek)
	if len(s.Langs) > 0 {
		langs := make([]string, 0, len(s.Langs))
		for _, l := range s.Langs {
			langs = append(langs, fmt.Sprintf("%s - %d", l.Lang, l.Games))
		}
		line("🌍 На каком языке: %s", strings.Join(langs, ", "))
	}

	total := 0
	for _, n := range s.Outcomes {
		total += n
	}
	line("")
	line("🔄 Раунды: %d", total)
	if total > 0 {
		line("Сыграли до конца: %d", s.Outcomes[game.RoundPlayed])
		line("Сменили задание: %d", s.Outcomes[game.RoundSkipped])
		line("Бросили после фото: %d", s.Outcomes[game.RoundDropped])
		line("Закончили игру посреди раунда: %d", s.Outcomes[game.RoundEnded])
		line("Разошлись: %d", s.Outcomes[game.RoundExpired])
	}
	if s.Outcomes[game.RoundPlayed] > 0 {
		line("В среднем за раунд: %.1f фото, %.1f голоса, %.1f мин", s.AvgPhotos, s.AvgVotes, s.AvgMinutes)
	}

	if len(s.Sources) > 0 {
		line("")
		line("🔗 Откуда пришли")
		for _, v := range s.Sources {
			name := v.Source
			if name == "" {
				name = "без метки"
			}
			line("%s: в личке %d, групп %d, из них играли %d", name, v.People, v.Groups, v.Played)
		}
	}

	if len(s.MostSkipped) > 0 {
		line("")
		line("👎 Чаще меняют")
		for _, t := range s.MostSkipped {
			line("%d из %d: %s", t.Skipped, t.Shown, t.Text)
		}
	}
	if len(s.MostPhotos) > 0 {
		line("")
		line("👍 Больше фото")
		for _, t := range s.MostPhotos {
			line("%.1f: %s", t.Photos, t.Text)
		}
	}
	return strings.TrimSpace(b.String())
}
