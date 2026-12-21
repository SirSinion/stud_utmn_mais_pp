package service

import (
	"context"
	"errors"

	"cosmic/internal/game/domain"
)

var (
	ErrNotFound  = errors.New("game not found")
	ErrForbidden = errors.New("players only")
)

type ApplyTurn func(*domain.State) (*domain.Turn, error)

type Games interface {
	Create(context.Context, *domain.State) error
	Get(context.Context, string) (*domain.State, error)
	Update(context.Context, string, ApplyTurn) (*domain.State, error)
	History(context.Context, string) ([]*domain.Turn, error)
}

type Service struct{ Games Games }

func (s Service) Move(ctx context.Context, id, player, action string) (*domain.State, error) {
	return s.Games.Update(ctx, id, func(state *domain.State) (*domain.Turn, error) {
		return state.Move(player, action)
	})
}
