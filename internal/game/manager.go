package game

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/kiselevos/memento_game_bot/internal/i18n"
	"github.com/kiselevos/memento_game_bot/internal/logging"
	"github.com/kiselevos/memento_game_bot/internal/models"
	"github.com/kiselevos/memento_game_bot/internal/tasks"
)

// GameManager - управляет активными игровыми сессиями
type GameManager struct {
	appCtx context.Context
	actors map[int64]*chatActor
	mu     sync.Mutex

	stats StatsRecorder
	tasks TaskStore

	// OnGameOver - игра в группе закончилась, может быть nil. Задаётся до запуска бота.
	OnGameOver func(GameSummary)
}

// NewGameManager создаёт и возвращает новый экземпляр GameManager
func NewGameManager(ctx context.Context, stats StatsRecorder, tasks TaskStore) *GameManager {
	if stats == nil {
		stats = NoopStatsRecorder{}
	}

	if tasks == nil {
		tasks = NoopTaskStore{}
	}

	return &GameManager{
		appCtx: ctx,
		actors: make(map[int64]*chatActor),
		mu:     sync.Mutex{},

		stats: stats,
		tasks: tasks,
	}
}

var (
	ErrNoSession          = fmt.Errorf("game: no active session")
	ErrNoTasksLeft        = fmt.Errorf("game: no tasks left")
	ErrRoundNotActive     = fmt.Errorf("game: round not active")
	ErrWrongState         = fmt.Errorf("game: wrong game state")
	ErrInvariantViolation = fmt.Errorf("game: invariant violation")
	ErrLoadTasksFromDB    = fmt.Errorf("game: failed to load tasks from db")
	ErrLoadTasksLocal     = fmt.Errorf("game: local failed to load tasks")
	ErrOnlyHost           = fmt.Errorf("game: not host")
	ErrSessionExists      = fmt.Errorf("game: session already exists")
	ErrVoteInProgress     = fmt.Errorf("%w: voting in progress", ErrWrongState)
)

// Механизм очереди во избежание data race
func (gm *GameManager) Do(chatID int64, fn func(a *chatActor) error) error {
	gm.mu.Lock()
	a, ok := gm.actors[chatID]
	if !ok {
		a = newChatActor(chatID)
		gm.actors[chatID] = a
	}
	a.pending++
	gm.mu.Unlock()

	reply := make(chan error, 1)
	a.inbox <- actorMsg{fn: fn, reply: reply}
	err := <-reply

	// Игры в чате нет и никто не ждёт - освобождаем память
	gm.mu.Lock()
	defer gm.mu.Unlock()
	a.pending--
	if a.pending == 0 && a.session == nil {
		delete(gm.actors, chatID)
		close(a.inbox)
	}
	return err
}

// Чтобы не тянуть sessions в handlers
func (gm *GameManager) DoWithSession(chatID int64, fn func(s *GameSession) error) error {
	return gm.Do(chatID, func(a *chatActor) error {
		if a.session == nil {
			return ErrNoSession
		}
		return fn(a.session)
	})
}

func (gm *GameManager) DoAsHost(
	chatID int64,
	userID int64,
	fn func(s *GameSession) error,
) error {
	return gm.Do(chatID, func(a *chatActor) error {
		if a.session == nil {
			return ErrNoSession
		}

		if a.session.Host.ID != userID {
			return ErrOnlyHost
		}

		a.session.touch()
		return fn(a.session)
	})
}

// StartNewGameSession - запускает новую игру. Если игра уже идёт - ErrSessionExists.
func (gm *GameManager) StartNewGameSession(chatID int64, user User, lang i18n.Lang) (bool, error) {
	return gm.startSession(chatID, user, lang, false, false)
}

// RestartGameSession - перезапускает игру, все очки стираются.
// Перезапустить может ведущий или админ чата (isChatAdmin), чтобы не зависеть от пропавшего ведущего.
func (gm *GameManager) RestartGameSession(chatID int64, user User, lang i18n.Lang, isChatAdmin bool) (bool, error) {
	return gm.startSession(chatID, user, lang, true, isChatAdmin)
}

// startSession - проверка и создание сессии выполняются в очереди чата атомарно,
// чтобы параллельные /startgame не создали две сессии.
func (gm *GameManager) startSession(chatID int64, user User, lang i18n.Lang, restart, isChatAdmin bool) (bool, error) {

	fallbackUsed := false
	var (
		record  *RoundRecord
		summary *GameSummary
	)

	err := gm.Do(chatID, func(a *chatActor) error {

		if a.session != nil {
			if !restart {
				return ErrSessionExists
			}
			if a.session.Host.ID != user.ID && !isChatAdmin {
				return ErrOnlyHost
			}

			// Закрываем запись старой сессии в БД
			if a.session.SessionID != 0 {
				dbCtx, cancel := gm.dbCtx()
				gm.stats.FinishSessionRecord(dbCtx, a.session.SessionID)
				cancel()
			}
		}

		// Достаем вопросы для игровой сессии
		taskList, fallback, err := gm.loadTasks(lang)
		if err != nil {
			return err
		}
		fallbackUsed = fallback

		if a.session != nil {
			record = a.session.roundRecord(RoundEnded, time.Now())
			summary = a.session.summary()
		}

		// Запись новой игровой сессии в БД
		dbCtx, cancel := gm.dbCtx()
		sessionID := gm.stats.CreateSessionRecord(dbCtx, chatID)
		cancel()

		a.session = &GameSession{
			SessionID:   sessionID,
			ChatID:      chatID,
			FSM:         NewFSM(),
			Host:        user,
			CountRounds: 1,
			CarrentTask: models.Task{},

			Score:     make(map[int64]int),
			UserNames: make(map[int64]string),
			Tasks:     taskList,
			Lang:      lang,

			LastActivity: time.Now(),
			StartedAt:    time.Now(),
		}
		return nil
	})

	gm.saveRound(record)
	gm.gameOver(summary)
	return fallbackUsed, err
}

// loadTasks - перемешанные задания на языке игры: из БД, а если она недоступна - вшитые в бинарник
func (gm *GameManager) loadTasks(lang i18n.Lang) (taskList []models.Task, fallbackUsed bool, err error) {
	dbCtx, cancel := gm.dbCtx()
	taskList, err = gm.tasks.GetActiveTaskList(dbCtx, string(lang), nil)
	cancel()

	if err != nil || len(taskList) == 0 {
		taskList, err = tasks.LoadTasksFromFile(lang)
		if err != nil {
			return nil, false, fmt.Errorf("%w: %w", ErrLoadTasksLocal, err)
		}
		fallbackUsed = true
	}

	tasks.ShuffleTasks(taskList)
	return taskList, fallbackUsed, nil
}

// TaskLangSwitch - результат смены языка заданий в текущей игре
type TaskLangSwitch struct {
	Reloaded     bool // задания заменены на новый язык
	NextGame     bool // раунды уже были: новый язык заданий будет со следующей игры
	FallbackUsed bool
	Host         User
	IntroMsgID   int // сообщение «Новая игра начата» на старом языке
}

// SwitchTaskLang - если игра ещё не дошла до первого раунда, заменяет задания на новый язык.
// Если раунды уже были, задания не трогаем: новый язык будет со следующей игры.
func (gm *GameManager) SwitchTaskLang(chatID int64, lang i18n.Lang) (TaskLangSwitch, error) {
	var res TaskLangSwitch

	err := gm.DoWithSession(chatID, func(s *GameSession) error {
		if s.Lang == lang {
			return nil
		}
		if s.CountRounds != 1 || s.FSM.Current() != WaitingState {
			res.NextGame = true
			return nil
		}

		taskList, fallback, err := gm.loadTasks(lang)
		if err != nil {
			return err
		}

		s.Tasks = taskList
		s.Lang = lang

		res = TaskLangSwitch{
			Reloaded:     true,
			FallbackUsed: fallback,
			Host:         s.Host,
			IntroMsgID:   s.IntroMsgID,
		}
		return nil
	})

	return res, err
}

// SetIntroMsgID - запоминаем сообщение «Новая игра начата», чтобы заменить его при смене языка
func (gm *GameManager) SetIntroMsgID(chatID int64, msgID int) error {
	return gm.DoWithSession(chatID, func(s *GameSession) error {
		s.IntroMsgID = msgID
		return nil
	})
}

// CheckFirstGame - Проверка на первую игру в группе.
func (gm *GameManager) CheckFirstGame(chatID int64) bool {
	dbCtx, cancel := gm.dbCtx()
	defer cancel()

	return gm.stats.IsFirstGame(dbCtx, chatID)
}

// Обработка раунда через сессию и запись в DB
func (gm *GameManager) StartNewRound(chatID, userID int64) (int, string, error) {

	var (
		round      int
		newTask    models.Task
		prevTaskID int64
		countPhoto int
		record     *RoundRecord
	)

	err := gm.DoAsHost(chatID, userID, func(s *GameSession) error {
		// Достаем текущий раунд
		round = s.CountRounds

		outcome := RoundSkipped
		if len(s.UsersPhoto) > 0 {
			outcome = RoundDropped
		}
		prev := s.roundRecord(outcome, time.Now())

		var err error
		prevTaskID, countPhoto, newTask, err = s.StartNewRound()
		if err == nil {
			record = prev
		}

		if errors.Is(err, ErrInvalidTransition) {
			return fmt.Errorf("%w: %v", ErrWrongState, err)
		}

		return err
	})

	if err != nil {
		return 0, "", err
	}

	gm.saveRound(record)

	// Запись таски в DB
	if prevTaskID != 0 && isGroupChat(chatID) {
		dbCtx, cancel := gm.dbCtx()
		gm.stats.IncrementTaskUsage(dbCtx, prevTaskID, int64(countPhoto))
		cancel()
	}

	return round, newTask.Text, nil
}

func (gm *GameManager) SubmitPhoto(chatID int64, user *User, fileID string) (userName string, replaced bool, err error) {
	return gm.submitPhoto(chatID, user, fileID, "", 0)
}

func (gm *GameManager) submitPhoto(chatID int64, user *User, fileID, albumID string, msgID int) (userName string, replaced bool, err error) {

	var (
		sessionID int64
		isNewUser bool
	)

	err = gm.DoWithSession(chatID, func(s *GameSession) error {

		if s.takeAlbumPart(user.ID, fileID, albumID, msgID) {
			return errAlbumPart
		}

		// Проверяем FSM
		if s.FSM.Current() != RoundStartState {
			return ErrRoundNotActive
		}

		// UsersPhoto nil
		if s.UsersPhoto == nil {
			slog.Default().Error("invariant violated: UsersPhoto is nil",
				"chat_id", chatID,
				"user_id", user.ID,
				"action", "submit_photo",
				"state", s.FSM.Current(),
			)
			logging.Notify(slog.LevelError, "invariant violated: UsersPhoto is nil",
				"chat_id", chatID,
				"user_id", user.ID,
				"state", s.FSM.Current(),
			)
			return ErrInvariantViolation
		}

		// Проверка на нового User
		if _, ok := s.UserNames[user.ID]; !ok {
			isNewUser = true
			sessionID = s.SessionID
		}

		s.touch()
		replaced = s.TakePhoto(user, fileID)
		userName = s.GetUserName(user.ID)
		return nil
	})

	if err != nil {
		return
	}

	// Запись статистики в DB
	if isNewUser {
		dbCtx, cancel := gm.dbCtx()
		gm.stats.StatsForStartNewGame(dbCtx, *user, sessionID)
		cancel()
	}

	return userName, replaced, nil
}

// VOTING PROCESS
// VoteResult - исход голосования и имя проголосовавшего (для сообщения в чат)
type VoteResult struct {
	Outcome   VoteOutcome
	VoterName string
}

func (gm *GameManager) StartVoting(chatID, userID int64) ([]VotePhoto, error) {
	var photos []VotePhoto

	err := gm.DoAsHost(chatID, userID, func(s *GameSession) error {
		if s.FSM.Current() == VoteState {
			return ErrVoteInProgress
		}

		items, err := s.StartVoting()
		if err != nil {
			if errors.Is(err, ErrInvalidTransition) {
				return fmt.Errorf("%w: %v", ErrWrongState, err)
			}
			return err
		}

		photos = items
		return nil
	})

	return photos, err
}

func (gm *GameManager) RegisterVote(chatID int64, voter *User, photoNum int) (*VoteResult, error) {

	var (
		outcome   VoteOutcome
		voterName string
	)

	err := gm.DoWithSession(chatID, func(s *GameSession) error {
		var err error
		outcome, err = s.RegisterVote(voter, photoNum)
		if outcome == VoteAccepted {
			s.touch()
			// Голосовать можно и без своего фото - тогда имени в сессии нет
			voterName = s.GetUserName(voter.ID)
			if voterName == "" {
				voterName = DisplayNameHTML(voter)
			}
			s.Voters = append(s.Voters, voterName)
		}
		return err
	})

	if errors.Is(err, ErrNoSession) {
		return &VoteResult{Outcome: VoteNoSession}, nil
	}
	if err != nil {
		return &VoteResult{Outcome: VoteFailed}, err
	}

	return &VoteResult{Outcome: outcome, VoterName: voterName}, nil
}

// Закончить голосование и получить очки
func (gm *GameManager) FinishVoting(chatID, userID int64) ([]PlayerScore, error) {
	scores, _, err := gm.finishVoting(chatID, userID, false)
	return scores, err
}

// FinishVotingIfActive - завершает голосование, если оно идёт. finished=false, если голосования не было.
func (gm *GameManager) FinishVotingIfActive(chatID, userID int64) (scores []PlayerScore, finished bool, err error) {
	return gm.finishVoting(chatID, userID, true)
}

func (gm *GameManager) finishVoting(chatID, userID int64, onlyIfActive bool) ([]PlayerScore, bool, error) {

	var (
		scores   []PlayerScore
		usersIDs []int64
		finished bool
		record   *RoundRecord
	)

	err := gm.DoAsHost(chatID, userID, func(s *GameSession) error {
		if onlyIfActive && s.FSM.Current() != VoteState {
			return nil
		}
		prev := s.roundRecord(RoundPlayed, time.Now())
		if err := s.FinishVoting(); err != nil {
			if errors.Is(err, ErrInvalidTransition) {
				return fmt.Errorf("%w: %v", ErrWrongState, err)
			}
			return err
		}
		usersIDs = s.GetPlayersIDs()
		scores = s.RoundScore()
		finished = true
		record = prev
		return nil
	})

	gm.saveRound(record)
	if err == nil && finished {
		dbCtx, cancel := gm.dbCtx()
		gm.stats.UsersVotesStatsUpdate(dbCtx, scores, usersIDs)
		cancel()
	}

	return scores, finished, err
}

// Сохранеям в сессии фото msg_id для последующего удаления
func (gm *GameManager) SaveVotePhotoMsgID(chatID int64, photoNum int, msgID int) error {
	return gm.DoWithSession(chatID, func(s *GameSession) error {
		s.VotePhotoMsgIDs[photoNum] = msgID
		return nil
	})
}

// Сохранеям в сессии системные msg_id для последующего удаления
func (gm *GameManager) SaveSystemMsgID(chatID int64, msgID int) error {
	return gm.DoWithSession(chatID, func(s *GameSession) error {

		s.SystemMsgIDs = append(s.SystemMsgIDs, msgID)
		return nil
	})
}

// ReplacePhotoMsg - запоминает новое «Фото принято» и возвращает то, которое теперь надо сократить.
// Если фото пришли одновременно, кнопка остаётся под самым нижним сообщением в чате.
func (gm *GameManager) ReplacePhotoMsg(chatID int64, msg PhotoMsg) (old PhotoMsg, err error) {
	err = gm.DoWithSession(chatID, func(s *GameSession) error {
		s.SystemMsgIDs = append(s.SystemMsgIDs, msg.ID)

		// Пока отправляли ответ, могло начаться голосование: тогда кнопка уже не нужна
		if s.FSM.Current() != RoundStartState || msg.ID < s.LastPhotoMsg.ID {
			old = msg
			return nil
		}
		old, s.LastPhotoMsg = s.LastPhotoMsg, msg
		return nil
	})
	return old, err
}

type CleanupIDs struct {
	VotePhotoMsgIDs []int
	SystemMsgIDs    []int
}

// popMsgIDs - забирает накопленные msg_id, повторно они не вернутся
func (s *GameSession) popMsgIDs() CleanupIDs {
	out := CleanupIDs{SystemMsgIDs: s.SystemMsgIDs}
	for _, msgID := range s.VotePhotoMsgIDs {
		out.VotePhotoMsgIDs = append(out.VotePhotoMsgIDs, msgID)
	}
	if s.TaskMsgID != 0 {
		out.VotePhotoMsgIDs = append(out.VotePhotoMsgIDs, s.TaskMsgID) // тоже убрать кнопку
	}
	s.TaskMsgID = 0
	s.VoteMsgID = 0
	s.VotePhotoMsgIDs = nil
	s.SystemMsgIDs = nil
	s.LastPhotoMsg = PhotoMsg{}
	return out
}

// Получаем photo_id для удаления
func (gm *GameManager) PopMsgIDs(chatID int64) (CleanupIDs, error) {
	var out CleanupIDs

	err := gm.DoWithSession(chatID, func(s *GameSession) error {
		out = s.popMsgIDs()
		return nil
	})
	return out, err
}

// Получить финальный счет игры
func (gm *GameManager) GetTotalScore(chatID int64) ([]PlayerScore, error) {
	var scores []PlayerScore

	err := gm.DoWithSession(chatID, func(s *GameSession) error {
		s.touch()
		scores = s.TotalScore()
		return nil
	})

	return scores, err
}

func (gm *GameManager) EndGame(chatID, userID int64) error {

	var (
		sessionID int64
		record    *RoundRecord
		summary   *GameSummary
	)

	err := gm.Do(chatID, func(a *chatActor) error {

		if a.session == nil {
			return ErrNoSession
		}

		if a.session.Host.ID != userID {
			return ErrOnlyHost
		}

		sessionID = a.session.SessionID
		record = a.session.roundRecord(RoundEnded, time.Now())
		summary = a.session.summary()

		a.session = nil
		return nil
	})

	if err != nil {
		return err
	}

	gm.saveRound(record)
	gm.gameOver(summary)
	if sessionID != 0 {

		dbCtx, cancel := gm.dbCtx()
		gm.stats.FinishSessionRecord(dbCtx, sessionID)
		cancel()
	}

	return nil
}

func (gm *GameManager) dbCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(gm.appCtx, 5*time.Second)
}

// Проверка на групповой чат
func isGroupChat(chatID int64) bool {
	return chatID < 0
}
