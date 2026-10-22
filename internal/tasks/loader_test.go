package tasks

import "testing"

func TestLoadTasksFromFile_Embedded(t *testing.T) {
	tasks, err := LoadTasksFromFile()
	if err != nil {
		t.Fatalf("LoadTasksFromFile error: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatalf("embedded tasks are empty")
	}
}
