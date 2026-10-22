package tasks

import (
	"testing"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
)

func TestLoadTasksFromFile_Embedded(t *testing.T) {
	counts := map[i18n.Lang]int{}
	for _, l := range i18n.Supported {
		tasks, err := LoadTasksFromFile(l)
		if err != nil {
			t.Fatalf("LoadTasksFromFile(%s) error: %v", l, err)
		}
		if len(tasks) == 0 {
			t.Fatalf("embedded tasks for %s are empty", l)
		}
		counts[l] = len(tasks)
	}

	if counts[i18n.RU] != counts[i18n.EN] {
		t.Fatalf("tasks count differs: ru=%d en=%d", counts[i18n.RU], counts[i18n.EN])
	}
}
