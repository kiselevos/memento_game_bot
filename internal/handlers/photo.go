package handlers

import (
	"fmt"
	"strings"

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
	ph.Bot.Handle(telebot.OnDocument, ph.HintPhotoAsFile)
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

	albumID := c.Message().AlbumID

	userName, replaced, silent, err := ph.GameManager.SubmitAlbumPhoto(chatID, &user, fileID, albumID, c.Message().ID)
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
	if silent {
		return nil
	}

	// Фото уже есть - сменить задание кнопкой больше нельзя
	if id := ph.GameManager.TakeTaskMsgID(chatID); id != 0 {
		_, _ = ph.Bot.EditReplyMarkup(&telebot.Message{ID: id, Chat: c.Chat()}, &telebot.ReplyMarkup{})
	}

	status := m.PhotoReceived
	if replaced {
		status = m.PhotoUpdate
	}
	short := fmt.Sprintf("<b>%s</b>, %s", m.Name(userName), status)

	full := short + "\n" + m.PhotoNextStep
	if albumID != "" {
		full = short + "\n" + m.PhotoAlbum + "\n" + m.PhotoNextStep
	}

	msg, err := ph.Bot.Send(
		c.Chat(),
		full,
		htmlOpts,
		keyboard([]telebot.InlineButton{startVoteBtn(m)}),
	)
	if err != nil || msg == nil {
		return nil
	}

	// Подпись и кнопка нужны только под последним фото, у прошлого сообщения их убираем
	old, err := ph.GameManager.ReplacePhotoMsg(chatID, game.PhotoMsg{ID: msg.ID, Text: short})
	if err == nil && old.ID != 0 {
		_, _ = ph.Bot.Edit(&telebot.Message{ID: old.ID, Chat: c.Chat()}, old.Text, htmlOpts)
	}

	return nil
}

// HintPhotoAsFile - картинку прислали файлом: в игру она не попадёт, подсказываем один раз за раунд
func (ph *PhotoHandlers) HintPhotoAsFile(c telebot.Context) error {
	doc := c.Message().Document
	if doc == nil || !strings.HasPrefix(doc.MIME, "image/") {
		return nil
	}

	chatID := c.Chat().ID
	if !ph.GameManager.NeedFileHint(chatID, c.Sender().ID) {
		return nil
	}

	msg, err := ph.Bot.Send(c.Chat(), msgs(ph.Langs, c).PhotoAsFile, &telebot.SendOptions{ReplyTo: c.Message()})
	if err == nil && msg != nil {
		_ = ph.GameManager.SaveSystemMsgID(chatID, msg.ID)
	}
	return err
}
