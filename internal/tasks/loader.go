package tasks

import (
	"encoding/json"
	"math/rand"

	"github.com/kiselevos/memento_game_bot/assets"
	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

// LoadTasksFromFile - запасные задания на нужном языке
func LoadTasksFromFile(lang i18n.Lang) ([]models.Task, error) {

	data := assets.TasksEN
	if lang == i18n.RU {
		data = assets.TasksRU
	}

	var tasks []models.Task

	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func ShuffleTasks(tasks []models.Task) {
	rand.Shuffle(len(tasks), func(i, j int) {
		tasks[i], tasks[j] = tasks[j], tasks[i]
	})
}
