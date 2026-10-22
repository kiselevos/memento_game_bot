package i18n

import "strings"

// Lang - язык интерфейса и заданий
type Lang string

const (
	RU Lang = "ru"
	EN Lang = "en"
)

// Supported - поддерживаемые языки в порядке показа на кнопках
var Supported = []Lang{RU, EN}

// Detect - язык по language_code из Telegram: русский для ru, иначе английский
func Detect(tgLangCode string) Lang {
	if strings.HasPrefix(strings.ToLower(tgLangCode), "ru") {
		return RU
	}
	return EN
}

// Parse - разбор языка из строки (БД, callback data)
func Parse(s string) (Lang, bool) {
	for _, l := range Supported {
		if string(l) == s {
			return l, true
		}
	}
	return "", false
}

// T - тексты для языка. Неизвестный язык - английский.
func T(l Lang) *Messages {
	if l == RU {
		return &ru
	}
	return &en
}

// Name - имя игрока или «анонимный» фолбэк, если имени нет
func (m *Messages) Name(name string) string {
	if name == "" {
		return m.UnknownPerson
	}
	return name
}
