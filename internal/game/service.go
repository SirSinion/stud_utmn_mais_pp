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
