package handlers

import (
	"github.com/kiselevos/memento_game_bot/internal/botinterface"
	"github.com/kiselevos/memento_game_bot/internal/chatlang"
	"github.com/kiselevos/memento_game_bot/internal/feedback"
	"github.com/kiselevos/memento_game_bot/internal/game"
	"github.com/kiselevos/memento_game_bot/internal/repositories"

	"gopkg.in/telebot.v3"
)

type Handlers struct {
	Game     *GameHandlers
	Vote     *VoteHandlers
	Score    *ScoreHandlers
	Feedback *FeedbackHandlers
	Round    *RoundHandlers
	Photo    *PhotoHandlers
	Language *LanguageHandlers
	Stats    *StatsHandlers
}

func NewHandlers(
	bot botinterface.BotInterface,
	fm *feedback.FeedbackManager,
	fr *repositories.FeedbackRepo,
	adminsID []int64,
	botInfo *telebot.User,
	gm *game.GameManager,
	langs *chatlang.Service,
	sources SourceStore,
	stats *repositories.StatsRepo,
) *Handlers {

	h := &Handlers{
		Game:     NewGameHandlers(bot, gm, botInfo, langs),
		Round:    NewRoundHandlers(bot, gm, langs),
		Vote:     NewVoteHandlers(bot, gm, langs),
		Score:    NewScoreHandlers(bot, gm, langs),
		Feedback: NewFeedbackHandler(bot, fm, adminsID, botInfo.Username, fr, langs),
		Photo:    NewPhotoHandlers(bot, gm, langs),
		Language: NewLanguageHandlers(bot, gm, langs),
		Stats:    &StatsHandlers{Bot: bot, AdminsID: adminsID, Summary: stats.Summary},
	}

	h.Round.GameHandlers = h.Game
	h.Round.VoteHandlers = h.Vote
	h.Game.FeedbackHandlers = h.Feedback
	h.Game.Sources = sources
	h.Language.GameHandlers = h.Game

	return h
}

func (h *Handlers) RegisterAll() {
	h.Game.Register()
	h.Vote.Register()
	h.Score.Register()
	h.Feedback.Register()
	h.Round.Register()
	h.Photo.Register()
	h.Language.Register()
	h.Stats.Register()
}
