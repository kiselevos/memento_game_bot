package tasks

import (
	"encoding/json"
	"math/rand"

	messages "github.com/kiselevos/memento_game_bot/assets"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

func LoadTasksFromFile() ([]models.Task, error) {

	var tasks []models.Task

	err := json.Unmarshal(messages.TasksJSON, &tasks)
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
