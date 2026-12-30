package repositories

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

func mustExec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := testDatabase.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func TestStats_Empty(t *testing.T) {
	cleanDB(t)
	s, err := NewStatsRepo(testDatabase).Summary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.GroupsAdded != 0 || s.Games != 0 || len(s.Sources)+len(s.Langs) != 0 {
		t.Errorf("want zeros, got %+v", s)
	}
}

func TestStats_Summary(t *testing.T) {
	cleanDB(t)
	ctx := context.Background()

	mustExec(t, `INSERT INTO tasks (id, text) VALUES (1, 'good'), (2, 'boring')`)
	mustExec(t, `INSERT INTO chats (chat_id, lang, source) VALUES
		(10, 'ru', 'site'), (11, 'en', NULL), (-1, 'ru', 'site'), (-2, 'en', NULL), (-3, 'ru', NULL)`)
	// -1 играла в два разных дня, -2 начала и не сыграла, -3 только добавила, 10 - проба в личке
	mustExec(t, `INSERT INTO sessions (id, chat_id, players, started_at) VALUES
		(1, -1, 3, now() - interval '10 days'), (2, -1, 4, now()), (3, -2, 0, now()), (4, 10, 1, now())`)

	repo := NewStatsRepo(testDatabase)
	now := time.Now()
	for _, r := range []game.RoundRecord{
		{SessionID: 2, TaskID: 1, Outcome: game.RoundPlayed, Photos: 4, Votes: 3},
		{SessionID: 2, TaskID: 2, Outcome: game.RoundPlayed, Photos: 2, Votes: 1},
		{SessionID: 2, TaskID: 2, Outcome: game.RoundSkipped},
		{SessionID: 2, TaskID: 0, Outcome: game.RoundEnded}, // запасное задание не из БД
	} {
		r.Lang, r.StartedAt, r.EndedAt = i18n.EN, now.Add(-2*time.Minute), now
		if err := repo.AddRound(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := &Summary{
		GroupsAdded: 3, GroupsStarted: 2, GroupsPlayed: 1, GroupsReturned: 1,
		Games: 2, GamesWeek: 1,
		Langs:     []LangStat{{"en", 1}, {"ru", 1}}, // у старой игры - язык чата
		Outcomes:  map[game.RoundOutcome]int{game.RoundPlayed: 2, game.RoundSkipped: 1, game.RoundEnded: 1},
		AvgPhotos: 3, AvgVotes: 2, AvgMinutes: 2,
		Sources:     []SourceStat{{"", 1, 2, 0}, {"site", 1, 1, 1}},
		MostSkipped: []TaskStat{{"boring", 2, 1, 2}},
		MostPhotos:  []TaskStat{{"good", 1, 0, 4}, {"boring", 2, 1, 2}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestChatRepo_Source(t *testing.T) {
	cleanDB(t)
	ctx := context.Background()
	repo := NewChatRepo(testDatabase)
	mustExec(t, `INSERT INTO chats (chat_id, lang, created_at) VALUES
		(1, 'ru', now()), (2, 'ru', now() - interval '1 day'), (-1, 'ru', now()), (-2, 'ru', now())`)

	check := func(chatID int64, want string) {
		t.Helper()
		var got string
		if err := testDatabase.QueryRow(`SELECT COALESCE(source, '') FROM chats WHERE chat_id = $1`, chatID).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("chat %d: source %q, want %q", chatID, got, want)
		}
	}

	for _, s := range []struct {
		chat   int64
		source string
	}{{1, "site"}, {1, "tlg"}, {2, "site"}} {
		if err := repo.SetSource(ctx, s.chat, s.source); err != nil {
			t.Fatal(err)
		}
	}
	check(1, "site") // первая ссылка
	check(2, "")     // пользовался ботом и раньше

	for group, user := range map[int64]int64{-1: 1, -2: 2} {
		if err := repo.InheritSource(ctx, group, user); err != nil {
			t.Fatal(err)
		}
	}
	check(-1, "site")
	check(-2, "")
}
