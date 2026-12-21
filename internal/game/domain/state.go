package domain

import "errors"

var (
	ErrPlayers  = errors.New("need 2–4 players")
	ErrFinished = errors.New("game over")
	ErrTurn     = errors.New("not your turn")
	ErrEnergy   = errors.New("not enough energy")
	ErrAction   = errors.New("use scan or charge")
)

type State struct {
	ID     string `json:"id"`
	Ships  []Ship `json:"ships"`
	Turn   int32  `json:"turn"`
	Winner string `json:"winner"`
	Price  int32  `json:"price"`
}

type Ship struct {
	Player  string `json:"player"`
	Energy  int32  `json:"energy"`
	Signals int32  `json:"signals"`
}

type Turn struct {
	Number  int32  `json:"number"`
	Player  string `json:"player"`
	Action  string `json:"action"`
	Energy  int32  `json:"energy"`
	Signals int32  `json:"signals"`
}

func New(id string, players []string) (*State, error) {
	if len(players) < 2 || len(players) > 4 {
		return nil, ErrPlayers
	}
	state := &State{ID: id, Price: 2}
	for _, player := range players {
		state.Ships = append(state.Ships, Ship{Player: player, Energy: 2})
	}
	return state, nil
}

func (s *State) HasPlayer(player string) bool {
	for _, ship := range s.Ships {
		if ship.Player == player {
			return true
		}
	}
	return false
}
