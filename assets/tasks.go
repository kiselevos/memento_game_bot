package assets

import _ "embed"

// Запасные списки заданий, вшитые в бинарник (если БД недоступна).
var (
	//go:embed tasks.ru.json
	TasksRU []byte

	//go:embed tasks.en.json
	TasksEN []byte
)
