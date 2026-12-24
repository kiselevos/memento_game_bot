package game

import (
	"errors"
	"fmt"
)

type State string
type Event string

const (
	// Состояния
	WaitingState    State = "waiting"
	RoundStartState State = "round_start"
	VoteState       State = "voting"

	// События
	EventStartRound Event = "start_round"
	EventStartVote  Event = "start_vote"
	EventFinishVote Event = "finish_vote"
	EventCloseRound Event = "close_round" // раунд бросили, фото не показываем
)

type FSM struct {
	current      State
	transistions map[State]map[Event]State
}

func NewFSM() *FSM {
	return &FSM{
		current: WaitingState,
		transistions: map[State]map[Event]State{
			WaitingState: {
				EventStartRound: RoundStartState,
			},
			RoundStartState: {
				EventStartRound: RoundStartState,
				EventStartVote:  VoteState,
				EventCloseRound: WaitingState,
			},
			// Новый раунд только после завершения голосования, иначе теряются очки и статистика
			VoteState: {
				EventFinishVote: WaitingState,
			},
		},
	}
}

func (f *FSM) Current() State {
	return f.current
}

var ErrInvalidTransition = errors.New("fsm: invalid transition")

// CanTrigger - проверка перехода без смены состояния
func (f *FSM) CanTrigger(event Event) bool {
	_, ok := f.transistions[f.current][event]
	return ok
}

func (f *FSM) Trigger(event Event) error {
	next, ok := f.transistions[f.current][event]
	if !ok {
		return fmt.Errorf("%w: %s --(%s)--> ?", ErrInvalidTransition, f.current, event)
	}
	f.current = next
	return nil
}

// ForceState - для тестирования
func (f *FSM) ForceState(newState State) {
	f.current = newState
}
