package messages

import _ "embed"

// TasksJSON - запасной список заданий, вшитый в бинарник.
//
//go:embed tasks.json
var TasksJSON []byte
