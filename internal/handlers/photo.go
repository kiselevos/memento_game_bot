package handlers

import (
	"fmt"

	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"

	"gopkg.in/telebot.v3"
)

type PhotoHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service
}

func NewPhotoHandlers(bot botinterface.BotInterface, gm *game.GameManager, langs *chatlang.Service) *PhotoHandlers {
	return &PhotoHandlers{
		Bot:         bot,
		GameManager: gm,
		Langs:       langs,
	}
}

func (ph *PhotoHandlers) Register() {
	ph.Bot.Handle(telebot.OnPhoto, ph.TakeUserPhoto)
}

// TakeUserPhoto - обирает фото только в уловиях запущенного раунда.
func (ph *PhotoHandlers) TakeUserPhoto(c telebot.Context) error {
	chatID := c.Chat().ID
	user := game.GetUserFromTelebot(c.Sender())

	photo := c.Message().Photo
	if photo == nil {
		return nil
	}
	fileID := photo.File.FileID

	userName, replaced, err := ph.GameManager.SubmitPhoto(chatID, &user, fileID)
	if err != nil {
		switch err {
		case game.ErrNoSession:
			return nil
		case game.ErrRoundNotActive:
			return nil
		default:
			return nil
		}
	}

	m := msgs(ph.Langs, c)

	// Принимаем и удаялем фото
	_ = ph.Bot.Delete(c.Message())

	text := m.PhotoReceived
	if replaced {
		text = m.PhotoUpdate
	}

	msg, err := ph.Bot.Send(
		c.Chat(),
		fmt.Sprintf("<b>%s</b>, %s", m.Name(userName), text),
		htmlOpts,
		keyboard([]telebot.InlineButton{startVoteBtn(m)}),
	)

	if err == nil && msg != nil {
		ph.GameManager.SaveSystemMsgID(chatID, msg.ID)
	}

	return nil
}
