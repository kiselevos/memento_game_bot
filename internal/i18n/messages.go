package i18n

// Messages - все тексты бота, которые видят игроки.
// Поля с %s / %d - форматные строки.
type Messages struct {
	LanguageName string // название языка на кнопке выбора

	// Game
	UnknownPerson          string
	BotIsNotAdmin          string // просьба дать права: при добавлении в группу и при /startgame
	BotReady               string // права получены
	GameNotStarted         string
	GameAlreadyExist       string // %s - ведущий
	OnlyHostRules          string
	OnlyHostRulesWithName  string // %s - ведущий
	OnlyHostOrAdminRestart string
	CancelRestartMsg       string
	ContinueGameMsg        string
	RestartGameMsg         string
	TheEndMessages         string
	ErrorMessagesForUser   string
	RoundNotActive         string
	FinishVoteFirst        string
	ChangeTaskLate         string // нажали старую кнопку смены задания
	TaskDelayed            string // %d - секунд до повторной отправки задания
	FinishGameMessage      string
	RoundStartedMessage    string // %d - номер раунда
	RoundExpired           string // раунд закрыт сам: все разошлись
	GameStartedWithHost    string // %s - ведущий
	WelcomeSingleMessage   string
	WelcomeGroupMessage    string
	Preparing              string // анимация загрузки

	// Score
	FinalScoreTitle string
	GameScoreTitle  string
	RoundScoreTitle string

	// Vote
	VotedAlready         string
	VotedForSelf         string
	VotedNotActive       string
	VotedReceived        string
	VotersList           string // %s - имена через запятую
	VotingAlready        string
	VotingStartedMessage string
	VotingHint           string
	EmptyVotedResult     string

	// Photo
	NotEnoughPhoto string
	PhotoReceived  string
	PhotoUpdate    string
	PhotoAlbum     string // прислали несколько фото сразу
	PhotoAsFile    string
	PhotoNextStep  string // подпись только под последним принятым фото

	// Feedback
	AboutFeedback          string
	ThanksFeedbackMessage  string
	StartFeedbackMessage   string
	FeedbackCancelledAlert string
	FeedbackCancelled      string
	FeedbackLimit          string

	// Language
	LanguagePrompt          string
	LanguageChanged         string
	LanguageNextGame        string
	OnlyHostOrAdminLanguage string

	// Buttons
	BtnNewGame        string
	BtnGiveRights     string
	BtnAddToGroup     string
	BtnConfirmRestart string
	BtnCancelRestart  string
	BtnStartRound     string
	BtnChangeTask     string
	BtnStartVote      string
	BtnFinishVote     string
	BtnVoteFor        string // %d - номер фото
	BtnEndGame        string
	BtnFeedback       string
	BtnCancelFeedback string

	// Меню команд и профиль бота
	CmdStartGame        string
	CmdNewRound         string
	CmdVote             string
	CmdFinishVote       string
	CmdScore            string
	CmdEndGame          string
	CmdLanguage         string
	CmdFeedback         string
	BotDescription      string
	BotShortDescription string
}
