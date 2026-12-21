package domain

import "math/rand/v2"

func (s *State) Move(player, action string) (*Turn, error) {
	if s.Winner != "" {
		return nil, ErrFinished
	}
	ship := &s.Ships[int(s.Turn)%len(s.Ships)]
	if ship.Player != player {
		return nil, ErrTurn
	}
	if err := applyAction(s, ship, action); err != nil {
		return nil, err
	}
	s.Turn++
	s.Price = 1 + rand.Int32N(4)
	return &Turn{
		Number:  s.Turn,
		Player:  player,
		Action:  action,
		Energy:  ship.Energy,
		Signals: ship.Signals,
	}, nil
}
