package game

import (
	"errors"
	"slices"
)

// album - альбом игрока: Telegram присылает его фото отдельными сообщениями
type album struct {
	ID    string
	MsgID int // самое позднее принятое фото
}

// errAlbumPart - ещё одно фото из уже принятого альбома, отвечать на него не нужно
var errAlbumPart = errors.New("game: part of accepted album")

// takeAlbumPart - true, если это продолжение уже принятого альбома. В игру идёт последнее фото.
func (s *GameSession) takeAlbumPart(userID int64, fileID, albumID string, msgID int) bool {
	if albumID == "" {
		return false
	}

	prev, ok := s.Albums[userID]
	if !ok || prev.ID != albumID {
		if s.FSM.Current() == RoundStartState {
			if s.Albums == nil {
				s.Albums = make(map[int64]album)
			}
			s.Albums[userID] = album{ID: albumID, MsgID: msgID}
		}
		return false
	}

	// Обработчики работают параллельно, поэтому порядок определяем по номеру сообщения
	if _, inRound := s.UsersPhoto[userID]; inRound && s.FSM.Current() == RoundStartState && msgID > prev.MsgID {
		s.UsersPhoto[userID] = fileID
		s.Albums[userID] = album{ID: albumID, MsgID: msgID}
	}
	return true
}

// SubmitAlbumPhoto - фото из альбома. silent=true, если на этот альбом уже ответили.
func (gm *GameManager) SubmitAlbumPhoto(chatID int64, user *User, fileID, albumID string, msgID int) (userName string, replaced, silent bool, err error) {
	userName, replaced, err = gm.submitPhoto(chatID, user, fileID, albumID, msgID)
	if errors.Is(err, errAlbumPart) {
		return "", false, true, nil
	}
	return userName, replaced, false, err
}

// NeedFileHint - true, если идёт раунд и игроку ещё не подсказывали, что файл в игру не попадёт
func (gm *GameManager) NeedFileHint(chatID, userID int64) bool {
	need := false
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		if s.FSM.Current() != RoundStartState || s.FileHints[userID] {
			return nil
		}
		s.FileHints[userID] = true
		need = true
		return nil
	})
	return need
}

// SetTaskMsgID - запоминает сообщение с заданием, под которым есть кнопка смены.
// false, если фото уже начали приходить и кнопку пора убрать.
func (gm *GameManager) SetTaskMsgID(chatID int64, msgID int) (keepButton bool) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		if s.FSM.Current() == RoundStartState && len(s.UsersPhoto) == 0 {
			s.TaskMsgID = msgID
			keepButton = true
		}
		return nil
	})
	return keepButton
}

// TakeTaskMsgID - сообщение, у которого надо убрать кнопку смены задания. 0, если убирать нечего.
func (gm *GameManager) TakeTaskMsgID(chatID int64) (msgID int) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		msgID, s.TaskMsgID = s.TaskMsgID, 0
		return nil
	})
	return msgID
}

// CanChangeTask - сменить задание кнопкой можно, пока никто не прислал фото
func (gm *GameManager) CanChangeTask(chatID int64) (ok bool) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		ok = s.FSM.Current() == RoundStartState && len(s.UsersPhoto) == 0
		return nil
	})
	return ok
}

// TakeLastPhotoMsg - последнее «Фото принято»: после начала голосования кнопка под ним не нужна
func (gm *GameManager) TakeLastPhotoMsg(chatID int64) (msg PhotoMsg) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		msg, s.LastPhotoMsg = s.LastPhotoMsg, PhotoMsg{}
		return nil
	})
	return msg
}

// IsTaskIn - игра всё ещё в этом состоянии и с этим заданием
func (gm *GameManager) IsTaskIn(chatID int64, state State, task string) (ok bool) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		ok = s.FSM.Current() == state && s.CarrentTask.Text == task
		return nil
	})
	return ok
}

// CurrentTaskText - задание текущего раунда
func (gm *GameManager) CurrentTaskText(chatID int64) (text string) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		text = s.CarrentTask.Text
		return nil
	})
	return text
}

// SetVoteMsgID - запоминает сообщение с кнопкой завершения, в нём же список проголосовавших
func (gm *GameManager) SetVoteMsgID(chatID int64, msgID int) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		if s.FSM.Current() == VoteState {
			s.VoteMsgID = msgID
		}
		s.SystemMsgIDs = append(s.SystemMsgIDs, msgID)
		return nil
	})
}

// UpdateVoteMsg - обновляет список проголосовавших. update вызывается в очереди чата,
// чтобы при одновременных голосах последним остался самый полный список.
func (gm *GameManager) UpdateVoteMsg(chatID int64, update func(msgID int, voters []string)) {
	_ = gm.DoWithSession(chatID, func(s *GameSession) error {
		if s.VoteMsgID != 0 && len(s.Voters) > 0 {
			update(s.VoteMsgID, slices.Clone(s.Voters))
		}
		return nil
	})
}
