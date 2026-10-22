package handlers

import (
	"github.com/kiselevos/memento_game_bot/internal/bot"
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/game"

	"gopkg.in/telebot.v3"
)

type ScoreHandlers struct {
	Bot         botinterface.BotInterface
	GameManager *game.GameManager
	Langs       *chatlang.Service
}

func NewScoreHandlers(bot botinterface.BotInterface, gm *game.GameManager, langs *chatlang.Service) *ScoreHandlers {
	return &ScoreHandlers{
		Bot:         bot,
		GameManager: gm,
		Langs:       langs,
	}
}

func (sh *ScoreHandlers) Register() {
	sh.Bot.Handle("/score", sh.HandleScore)
}

// HandleScore - показать общий счет данной сессии
func (sh *ScoreHandlers) HandleScore(c telebot.Context) error {
	chatID := c.Chat().ID
	m := msgs(sh.Langs, c)

	totalScore, err := sh.GameManager.GetTotalScore(chatID)

	if err != nil {
		return c.Send(m.GameNotStarted, htmlOpts, keyboard([]telebot.InlineButton{startGameBtn(m)}))
	}

	result := bot.RenderScore(m, m.GameScoreTitle, totalScore, false)
	return c.Send(result, htmlOpts)
}
