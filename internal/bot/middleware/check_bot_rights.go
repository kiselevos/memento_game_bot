package middleware

import (
	"errors"
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"

	"gopkg.in/telebot.v3"
)

var (
	ErrBotNotAdmin          = errors.New("bot is not admin")
	ErrBotStatusUnavailable = errors.New("bot status unavailable")
)

// CheckBotAdminRights - проверка является ли бот админом
func CheckBotAdminRights(c telebot.Context, botUser *telebot.User, bot botinterface.BotInterface) error {

	chat := c.Chat()

	if chat.Type == telebot.ChatPrivate {
		return nil
	}

	member, err := bot.ChatMemberOf(chat, botUser)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBotStatusUnavailable, err)
	}

	// Без права удалять сообщения фото остались бы в чате с именами авторов
	if member.Role != telebot.Administrator || !member.CanDeleteMessages {
		return ErrBotNotAdmin
	}

	return nil
}

// IsChatAdmin - является ли отправитель админом или создателем чата
func IsChatAdmin(c telebot.Context, bot botinterface.BotInterface) (bool, error) {
	chat := c.Chat()

	if chat.Type == telebot.ChatPrivate {
		return false, nil
	}

	member, err := bot.ChatMemberOf(chat, c.Sender())
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrBotStatusUnavailable, err)
	}

	return member.Role == telebot.Administrator || member.Role == telebot.Creator, nil
}
