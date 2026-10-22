package i18n

// Messages - все тексты бота, которые видят игроки.
// Поля с %s / %d - форматные строки.
type Messages struct {
	LanguageName string // название языка на кнопке выбора

	// Game
	UnknownPerson          string
	BotIsNotAdmin          string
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
	FinishGameMessage      string
	RoundStartedMessage    string // %d - номер раунда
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
	UserVoted            string // %s - проголосовавший
	VotingStartedMessage string
	VotingHint           string
	EmptyVotedResult     string

	// Photo
	NotEnoughPhoto string
	PhotoReceived  string
	PhotoUpdate    string

	// Feedback
	AboutFeedback          string
	ThanksFeedbackMessage  string
	StartFeedbackMessage   string
	FeedbackCancelledAlert string
	FeedbackCancelled      string

	// Language
	LanguagePrompt          string
	LanguageChanged         string
	LanguageNextGame        string
	OnlyHostOrAdminLanguage string

	// Buttons
	BtnNewGame        string
	BtnConfirmRestart string
	BtnCancelRestart  string
	BtnStartRound     string
	BtnChangeTask     string
	BtnStartVote      string
	BtnFinishVote     string
	BtnVoteFor        string // %d - номер фото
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
