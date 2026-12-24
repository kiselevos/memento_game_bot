package i18n

var en = Messages{
	LanguageName: "🇬🇧 English",

	// Game
	UnknownPerson: `🐠 Anonymous Sturgeon`,

	BotIsNotAdmin: `⚠️ I need admin rights for the game to work properly.
Make me an admin and try again.`,

	GameNotStarted: `❌ The game hasn't started yet!`,

	GameAlreadyExist: `⚠️ A game is already running. Host: <b>%s</b>.
Restarting will wipe the progress. Only the host or a chat admin can restart.`,

	OnlyHostRules: `🚫 Only the host can control the game.`,

	OnlyHostRulesWithName: `🚫 Only the host %s runs the game!`,

	OnlyHostOrAdminRestart: `🚫 Only the host or a chat admin can restart the game.`,

	CancelRestartMsg: `Okay, let's keep playing 👍`,
	ContinueGameMsg:  `👍 Continuing the current game.`,
	RestartGameMsg:   `♻️ Starting a new game. The old progress will be wiped.`,

	TheEndMessages: `🎉 All tasks have been used! Thanks for playing.`,

	ErrorMessagesForUser: `😵 Oops… something went wrong. Please try again.`,

	RoundNotActive: `⏸ There's no active round right now.`,

	ChangeTaskLate: `This button no longer works. New task: /newround`,

	FinishVoteFirst: `🗳 Finish the voting first, then we'll start a new round.`,

	FinishGameMessage: `🎉 Thanks for playing!
I hope you had a lovely evening ✨
Feedback and ideas for new tasks are always welcome.`,

	RoundStartedMessage: `🎲 Round %d has started!`,

	RoundExpired: `🌙 Time ran out, so the round was closed.`,

	GameStartedWithHost: `🎉 <b>A new game has started!</b>

👑 Tonight's host: <b>%s</b>

To keep things in order, I'll only respond to the host's commands.

🎯 <b>How a round works:</b>
1️⃣ The bot sends a task
2️⃣ You send a photo
3️⃣ When the host says so, the bot shows all photos in random order
4️⃣ Talk, guess and vote
5️⃣ Next up: /newround`,

	WelcomeSingleMessage: `👋 Hi!

Memento is a game for video calls,
for when it feels like there's nothing left to talk about.

Here in private chat you can figure out how it all works.
To play for real, add the bot to a group, start a call and press /startgame.`,

	WelcomeGroupMessage: `When the big news has been discussed
and the little things don't seem worth a conversation of their own,
Memento comes to the rescue ✨

This isn't a photo contest.
It's a reason to remember, laugh and get closer.

🔐 Photos are not stored or shared.
The bot only keeps points and stats.`,

	Preparing: `⏳ Getting ready`,

	// Score
	FinalScoreTitle: "🏁 Game over!\n\n📊 Final score:",
	GameScoreTitle:  "🏆 Current game score:",
	RoundScoreTitle: "⭐ Round results:",

	// Vote
	VotedAlready: `⚠️ You've already voted this round!`,

	VotedForSelf: `😄 Voting for yourself isn't fair!`,

	VotedNotActive: `⏳ Voting hasn't started yet or is already over.`,

	VotedReceived: `✅ Vote counted! Waiting for the results.`,

	VotersList: `🗳 Voted: %s`,

	VotingAlready: `🗳 Voting is already on.`,

	VotingStartedMessage: `🗳 Voting has started! Guess, chat and pick the best photo 💬`,

	VotingHint: `⏳ Once everyone who wants to has voted, the host can finish the voting`,

	EmptyVotedResult: `🤷 Nobody voted this round.`,

	// Photo
	NotEnoughPhoto: `😅 Nobody has sent a photo yet.
If the task didn't click, start a new round with /newround.`,

	PhotoReceived: `<b>✅ Photo received!</b>`,

	PhotoAlbum: `You sent several photos, the last one is in the game.`,

	PhotoAsFile: `📎 Files don't count in the game. Send it as a regular photo.`,

	PhotoNextStep: `Waiting for the others - or start the voting.`,

	PhotoUpdate: `<b>Your photo has been updated! ✅</b>`,

	// Feedback
	AboutFeedback: `✉️ Want to make the game better?

Send an idea for a task or any feedback.
Changed your mind? Tap "Cancel".`,

	ThanksFeedbackMessage: `✅ Thanks for the feedback!`,

	StartFeedbackMessage: `📝 Thanks for wanting to help!

To leave feedback, open a private chat with the bot using the button below.`,

	FeedbackCancelledAlert: `Feedback cancelled.`,
	FeedbackCancelled:      `Feedback has been cancelled.`,
	FeedbackLimit:          `🙏 Thanks, that's a lot of feedback! You can send more a bit later.`,

	// Language
	LanguagePrompt:          `🌐 Выберите язык / Choose language`,
	LanguageChanged:         `🌐 Chat language: English`,
	LanguageNextGame:        `Tasks in the new language will come with the next game.`,
	OnlyHostOrAdminLanguage: `🚫 Only the host or a chat admin can change the language.`,

	// Buttons
	BtnNewGame:        "New game",
	BtnConfirmRestart: "🆕 Start a new game",
	BtnCancelRestart:  "❌ Cancel",
	BtnStartRound:     "Start round",
	BtnChangeTask:     "🔁 Change task",
	BtnStartVote:      "Start voting",
	BtnFinishVote:     "Finish voting",
	BtnVoteFor:        "Vote for photo #%d",
	BtnEndGame:        "End game",
	BtnFeedback:       "Leave feedback",
	BtnCancelFeedback: "Cancel",

	// Меню команд и профиль бота
	CmdStartGame:  "Start a new game",
	CmdNewRound:   "New round or change the task",
	CmdVote:       "Start voting",
	CmdFinishVote: "Finish voting",
	CmdScore:      "Current score",
	CmdEndGame:    "End the game",
	CmdLanguage:   "Language / Язык",
	CmdFeedback:   "Leave feedback",

	BotDescription: `Memento is a game for video calls with friends.

The bot sends a task, everyone finds a matching photo in their gallery, then you share the stories behind them and vote.

Add the bot to a group, start a call and press /startgame.`,

	BotShortDescription: `A game for video calls: a task, a photo from your gallery, stories and votes.`,
}
