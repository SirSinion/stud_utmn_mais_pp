package game

import (
	"context"
	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Games interface {
	Create(context.Context, *api.State) error
	Get(context.Context, string) (*api.State, error)
	Update(context.Context, string, func(*api.State) (*api.Turn, error)) (*api.State, error)
	History(context.Context, string) ([]*api.Turn, error)
}
type Service struct{ Games Games }

func (s Service) Create(ctx context.Context, r *api.Room) (*api.State, error) {
	if len(r.Players) < 2 || len(r.Players) > 4 {
		return nil, status.Error(codes.InvalidArgument, "need 2–4 players")
	}
	if err := s.Games.Create(ctx, New(r)); err != nil {
		return nil, err
	}
	return s.Get(ctx, r.Id, r.Players[0])
}

func (s Service) Get(ctx context.Context, id, player string) (*api.State, error) {
	state, err := s.Games.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, ship := range state.Ships {
		if ship.Player == player {
			return state, nil
		}
	}
	return nil, status.Error(codes.PermissionDenied, "players only")
}

func (s Service) History(ctx context.Context, id, player string) ([]*api.Turn, error) {
	if _, err := s.Get(ctx, id, player); err != nil {
		return nil, err
	}
	return s.Games.History(ctx, id)
}

func (s Service) Move(ctx context.Context, id, player, action string) (*api.State, error) {
	return s.Games.Update(ctx, id, func(state *api.State) (*api.Turn, error) {
		if err := Move(state, player, action); err != nil {
			return nil, err
		}
		ship := state.Ships[int(state.Turn-1)%len(state.Ships)]
		return &api.Turn{Number: state.Turn, Player: player, Action: action, Energy: ship.Energy, Signals: ship.Signals}, nil
	})
}
