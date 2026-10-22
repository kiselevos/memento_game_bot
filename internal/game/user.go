package game

import (
	"html"
	"strings"

	"gopkg.in/telebot.v3"
)

type User struct {
	ID        int64
	Username  string
	FirstName string
}

// Достаем User из телеги
func GetUserFromTelebot(u *telebot.User) User {
	if u == nil {
		return User{}
	}

	return User{
		ID:        u.ID,
		Username:  u.Username,
		FirstName: u.FirstName,
	}
}

// Как обращаться к участнику. Пустая строка, если имени нет (фолбэк выбирают хендлеры по языку).
func DisplayNameHTML(u *User) string {
	if u == nil {
		return ""
	}

	// FirstName приоритет
	name := strings.TrimSpace(u.FirstName)
	if name != "" {
		return html.EscapeString(name)
	}

	// Если нет FirstName используем username
	if u.Username != "" {
		return "@" + html.EscapeString(u.Username)
	}

	return ""
}
