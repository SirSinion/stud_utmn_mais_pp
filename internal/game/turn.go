package game

import (
	"context"
	"math/rand/v2"

	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s Service) Move(ctx context.Context, id, player, action string) (*api.State, error) {
	return s.Games.Update(ctx, id, func(state *api.State) (*api.Turn, error) {
		return playTurn(state, player, action)
	})
}

func Move(s *api.State, player, action string) error {
	_, err := playTurn(s, player, action)
	return err
}

func playTurn(s *api.State, player, action string) (*api.Turn, error) {
	if s.Winner != "" {
		return nil, status.Error(codes.FailedPrecondition, "game over")
	}
	ship := s.Ships[int(s.Turn)%len(s.Ships)]
	if ship.Player != player {
		return nil, status.Error(codes.PermissionDenied, "not your turn")
	}
	if err := applyAction(s, ship, action); err != nil {
		return nil, err
	}
	s.Turn++
	s.Price = 1 + rand.Int32N(4)
	return &api.Turn{
		Number: s.Turn, Player: ship.Player, Action: action,
		Energy: ship.Energy, Signals: ship.Signals,
	}, nil
}
