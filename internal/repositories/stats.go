package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/db"
	"github.com/kiselevos/memento_game_bot/internal/game"
)

// statsTasks - сколько заданий показываем в каждом списке
const statsTasks = 5

// StatsRepo - история раундов и сводка для админа
type StatsRepo struct {
	db *sql.DB
}

func NewStatsRepo(db *db.Db) *StatsRepo {
	return &StatsRepo{db: db.DB}
}

func (repo *StatsRepo) AddRound(ctx context.Context, r game.RoundRecord) error {
	_, err := repo.db.ExecContext(ctx, `
INSERT INTO rounds (session_id, task_id, lang, outcome, photos, votes, started_at, ended_at)
VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5, $6, $7, $8)
`, r.SessionID, r.TaskID, string(r.Lang), string(r.Outcome), r.Photos, r.Votes, r.StartedAt, r.EndedAt)
	if err != nil {
		return fmt.Errorf("rounds add: %w", err)
	}
	return nil
}

// Summary - сводка по группам. Игры в личке не считаем: это пробы.
type Summary struct {
	GroupsAdded    int // бот написал в группе хотя бы раз
	GroupsStarted  int // начинали игру
	GroupsPlayed   int // прислали хотя бы одно фото
	GroupsReturned int // играли в разные дни

	Games, GamesWeek int // игры, где были фото
	Langs            []LangStat

	Outcomes    map[game.RoundOutcome]int
	AvgPhotos   float64 // среднее по сыгранным раундам
	AvgVotes    float64
	AvgMinutes  float64
	Sources     []SourceStat
	MostSkipped []TaskStat
	MostPhotos  []TaskStat
}

// LangStat - на каком языке играли
type LangStat struct {
	Lang  string
	Games int
}

type SourceStat struct {
	Source string // пусто - без метки
	People int    // открыли бота в личке
	Groups int
	Played int // из них группы, где играли
}

type TaskStat struct {
	Text    string
	Shown   int
	Skipped int
	Photos  float64 // среднее число фото, когда задание играли
}

func (repo *StatsRepo) Summary(ctx context.Context) (*Summary, error) {
	s := &Summary{Outcomes: map[game.RoundOutcome]int{}}

	err := repo.db.QueryRowContext(ctx, `
WITH g AS (
  SELECT chat_id,
         bool_or(players > 0) AS played,
         count(DISTINCT started_at::date) FILTER (WHERE players > 0) AS days
  FROM sessions WHERE chat_id < 0 GROUP BY chat_id
)
SELECT
  (SELECT count(*) FROM (SELECT chat_id FROM chats WHERE chat_id < 0 UNION SELECT chat_id FROM g) a),
  (SELECT count(*) FROM g),
  (SELECT count(*) FROM g WHERE played),
  (SELECT count(*) FROM g WHERE days > 1),
  (SELECT count(*) FROM sessions WHERE chat_id < 0 AND players > 0),
  (SELECT count(*) FROM sessions WHERE chat_id < 0 AND players > 0 AND started_at > now() - interval '7 days'),
  (SELECT COALESCE(avg(photos), 0)::float8 FROM rounds WHERE outcome = 'played'),
  (SELECT COALESCE(avg(votes), 0)::float8 FROM rounds WHERE outcome = 'played'),
  (SELECT COALESCE(avg(extract(epoch FROM ended_at - started_at)) / 60, 0)::float8 FROM rounds WHERE outcome = 'played')
`).Scan(&s.GroupsAdded, &s.GroupsStarted, &s.GroupsPlayed, &s.GroupsReturned,
		&s.Games, &s.GamesWeek, &s.AvgPhotos, &s.AvgVotes, &s.AvgMinutes)
	if err != nil {
		return nil, fmt.Errorf("stats totals: %w", err)
	}

	// У игр до появления истории раундов известен только язык чата
	err = repo.each(ctx, `
SELECT COALESCE(
         (SELECT r.lang FROM rounds r WHERE r.session_id = s.id ORDER BY r.id DESC LIMIT 1),
         (SELECT c.lang FROM chats c WHERE c.chat_id = s.chat_id),
         '?') AS lang,
       count(*)
FROM sessions s
WHERE s.chat_id < 0 AND s.players > 0
GROUP BY 1
ORDER BY 2 DESC, 1
`, func(rows *sql.Rows) error {
		var v LangStat
		if err := rows.Scan(&v.Lang, &v.Games); err != nil {
			return err
		}
		s.Langs = append(s.Langs, v)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("stats langs: %w", err)
	}

	err = repo.each(ctx, `SELECT outcome, count(*) FROM rounds GROUP BY outcome`, func(rows *sql.Rows) error {
		var (
			outcome string
			n       int
		)
		if err := rows.Scan(&outcome, &n); err != nil {
			return err
		}
		s.Outcomes[game.RoundOutcome(outcome)] = n
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("stats outcomes: %w", err)
	}

	err = repo.each(ctx, `
SELECT COALESCE(c.source, ''),
       count(*) FILTER (WHERE c.chat_id > 0),
       count(*) FILTER (WHERE c.chat_id < 0),
       count(*) FILTER (WHERE c.chat_id < 0 AND EXISTS (
         SELECT 1 FROM sessions s WHERE s.chat_id = c.chat_id AND s.players > 0))
FROM chats c
GROUP BY 1
ORDER BY count(*) DESC, 1
`, func(rows *sql.Rows) error {
		var v SourceStat
		if err := rows.Scan(&v.Source, &v.People, &v.Groups, &v.Played); err != nil {
			return err
		}
		s.Sources = append(s.Sources, v)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("stats sources: %w", err)
	}

	if s.MostSkipped, err = repo.tasks(ctx, `skipped > 0`, `skipped::float8 / shown DESC, skipped DESC`); err != nil {
		return nil, err
	}
	if s.MostPhotos, err = repo.tasks(ctx, `photos > 0`, `photos DESC, shown DESC`); err != nil {
		return nil, err
	}
	return s, nil
}

// tasks - список заданий, where и order - только константы из этого файла
func (repo *StatsRepo) tasks(ctx context.Context, where, order string) ([]TaskStat, error) {
	var out []TaskStat
	err := repo.each(ctx, `
SELECT text, shown, skipped, photos FROM (
  SELECT t.id, t.text,
         count(*) AS shown,
         count(*) FILTER (WHERE r.outcome = 'skipped') AS skipped,
         COALESCE(avg(r.photos) FILTER (WHERE r.outcome = 'played'), 0)::float8 AS photos
  FROM rounds r JOIN tasks t ON t.id = r.task_id
  GROUP BY t.id, t.text
) q
WHERE `+where+` ORDER BY `+order+`, id LIMIT $1`, func(rows *sql.Rows) error {
		var v TaskStat
		if err := rows.Scan(&v.Text, &v.Shown, &v.Skipped, &v.Photos); err != nil {
			return err
		}
		out = append(out, v)
		return nil
	}, statsTasks)
	if err != nil {
		return nil, fmt.Errorf("stats tasks: %w", err)
	}
	return out, nil
}

func (repo *StatsRepo) each(ctx context.Context, query string, scan func(*sql.Rows) error, args ...any) error {
	rows, err := repo.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}
