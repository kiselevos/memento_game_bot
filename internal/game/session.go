package game

import (
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/models"
)

// GameSession - Хранит данные о конкретной партии игры
type GameSession struct {

	// Постоянные
	SessionID   int64            // ID сессии для статистики
	ChatID      int64            // Номер чата, где идет игра
	Host        User             // Ведущий игры для управления
	Score       map[int64]int    // Мапа с очками юзеров
	UserNames   map[int64]string //Список участников партии
	CountRounds int              // Сыгранные раунды
	Tasks       []models.Task    // Задания для данной игры
	Lang        i18n.Lang        // Язык заданий этой игры
	IntroMsgID  int              // Сообщение «Новая игра начата» - для замены при смене языка

	LastActivity time.Time // Последнее действие в игре: раунд, фото, голос, счёт

	StartedAt      time.Time // когда начали игру
	PlayedUntil    time.Time // последнее фото, голос или итоги - по ним считаем, сколько играли
	RoundStartedAt time.Time // когда начался текущий раунд, ноль - раунда нет

	// Обнуляющиеся при новом раунде

	FSM              *FSM             // Машина состояний
	Votes            map[int64]int64  // Кто кому отдал свой голос в раунде
	UsersPhoto       map[int64]string // Хранение фотографий, отпрвленных юзером
	CarrentTask      models.Task      // Текущее задание
	IndexPhotoToUser map[int]int64    // Мапа для голосования(Индекс очердности фото к игроку)
	VotePhotoMsgIDs  map[int]int      // Мапа для хранения msgID для удаления кнопок
	SystemMsgIDs     []int            // Слайс для хранения msgID для удаления системных сообщений
	LastPhotoMsg     PhotoMsg         // Последнее «Фото принято» - единственное с кнопкой голосования
	TaskMsgID        int              // Задание с кнопкой смены, 0 - кнопки уже нет
	VoteMsgID        int              // Сообщение со списком проголосовавших
	Voters           []string         // Имена проголосовавших по порядку
	FileHints        map[int64]bool   // Кому подсказали, что файл в игру не попадёт

	// Не обнуляется: хвост альбома может прийти уже в новом раунде
	Albums map[int64]album
}

// PhotoMsg - сообщение «Фото принято» и его короткий текст, без подписи и кнопки
type PhotoMsg struct {
	ID   int
	Text string
}

var ErrNoPhotosToVote = fmt.Errorf("game: no photos to vote")

// VoteOutcome - исход голосования, текст по нему выбирают хендлеры
type VoteOutcome int

const (
	VoteAccepted VoteOutcome = iota
	VoteNotActive
	VoteAlready
	VoteForSelf
	VoteNoSession
	VoteFailed
)

type PlayerScore struct {
	UserID   int64
	UserName string
	Value    int
}

// Проверка ведущего игры
func (s *GameSession) IsHost(userID int64) bool {
	return s.Host.ID == userID
}

// GetUserName - возвращает имя или ник пользователя. Пустая строка, если имени нет.
func (s *GameSession) GetUserName(userID int64) string {
	return s.UserNames[userID]
}

func (s *GameSession) TotalScore() []PlayerScore {
	return s.scoreFromMap(s.Score)
}

func (s *GameSession) RoundScore() []PlayerScore {
	voteCount := make(map[int64]int)
	for _, votedFor := range s.Votes {
		voteCount[votedFor]++
	}
	return s.scoreFromMap(voteCount)
}

// Возвращаем ID участников раунда для статистики
func (s *GameSession) GetPlayersIDs() []int64 {
	ids := make([]int64, 0, len(s.UsersPhoto))
	for id := range s.UsersPhoto {
		ids = append(ids, id)
	}
	return ids
}

func (s *GameSession) scoreFromMap(data map[int64]int) []PlayerScore {
	var result []PlayerScore

	for userID, val := range data {
		result = append(result, PlayerScore{
			UserID:   userID,
			UserName: s.GetUserName(userID),
			Value:    val,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result
}

func (s *GameSession) TakePhoto(user *User, photoID string) bool {

	if _, ok := s.UserNames[user.ID]; !ok {
		s.UserNames[user.ID] = DisplayNameHTML(user)
	}

	// Проверяем на уже существующее фото.
	_, existed := s.UsersPhoto[user.ID]
	s.UsersPhoto[user.ID] = photoID
	s.PlayedUntil = time.Now()

	return existed
}

// Начало нового раунда
func (s *GameSession) StartNewRound() (prevTaskID int64, countPhoto int, task models.Task, err error) {
	prevTaskID = s.CarrentTask.ID
	countPhoto = len(s.UsersPhoto)

	newTask := models.Task{}

	// Сначала проверяем переход и наличие заданий, чтобы при ошибке не менять состояние
	if !s.FSM.CanTrigger(EventStartRound) {
		return prevTaskID, 0, newTask, fmt.Errorf("start new round: %w: %s --(%s)--> ?",
			ErrInvalidTransition, s.FSM.Current(), EventStartRound)
	}

	if len(s.Tasks) == 0 {
		return prevTaskID, countPhoto, newTask, ErrNoTasksLeft
	}

	if err := s.FSM.Trigger(EventStartRound); err != nil {
		return prevTaskID, 0, newTask, fmt.Errorf("start new round: %w", err)
	}

	s.CarrentTask, err = s.NextTask()
	if err != nil {
		return prevTaskID, countPhoto, newTask, err
	}

	newTask = s.CarrentTask

	// готовимсся к новому раунду
	s.UsersPhoto = make(map[int64]string)
	// Чистим предыдущее голосование
	s.Votes = make(map[int64]int64)
	s.IndexPhotoToUser = make(map[int]int64)
	s.VotePhotoMsgIDs = make(map[int]int)
	s.Voters = nil
	s.FileHints = make(map[int64]bool)
	s.RoundStartedAt = time.Now()

	return prevTaskID, countPhoto, newTask, nil
}

type VotePhoto struct {
	Num     int
	UserID  int64
	PhotoID string
}

func (s *GameSession) StartVoting() ([]VotePhoto, error) {
	if len(s.UsersPhoto) == 0 {
		return nil, ErrNoPhotosToVote
	}

	if err := s.FSM.Trigger(EventStartVote); err != nil {
		return nil, fmt.Errorf("start voting: %w", err)
	}

	items := make([]VotePhoto, 0, len(s.UsersPhoto))
	for uid, pid := range s.UsersPhoto {
		items = append(items, VotePhoto{UserID: uid, PhotoID: pid})
	}

	rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

	for i := range items {
		items[i].Num = i + 1
		s.IndexPhotoToUser[items[i].Num] = items[i].UserID
	}

	return items, nil
}

func (s *GameSession) RegisterVote(voter *User, photoNum int) (VoteOutcome, error) {

	if s.FSM.Current() != VoteState {
		return VoteNotActive, nil
	}

	if _, voted := s.Votes[voter.ID]; voted {
		return VoteAlready, nil
	}

	targetUserID, ok := s.IndexPhotoToUser[photoNum]
	if !ok {
		return VoteFailed, fmt.Errorf("unknown photo num")
	}

	if targetUserID == voter.ID {
		return VoteForSelf, nil
	}

	s.Votes[voter.ID] = targetUserID
	s.Score[targetUserID]++
	s.PlayedUntil = time.Now()

	return VoteAccepted, nil
}

func (s *GameSession) FinishVoting() error {
	if err := s.FSM.Trigger(EventFinishVote); err != nil {
		return fmt.Errorf("finish voting: %w", err)
	}

	// Считаем завершенные раунды.
	s.CountRounds++
	s.RoundStartedAt = time.Time{}
	return nil
}

// Получение нового вопроса
func (s *GameSession) NextTask() (models.Task, error) {
	if len(s.Tasks) == 0 {
		return models.Task{}, ErrNoTasksLeft
	}

	// Вопросы уже перемешаны, берем последний и удаляем его
	lastIndex := len(s.Tasks) - 1
	task := s.Tasks[lastIndex]

	s.Tasks = s.Tasks[:lastIndex]

	return task, nil
}
