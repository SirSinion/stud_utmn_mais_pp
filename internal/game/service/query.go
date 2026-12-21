package service

import (
	"context"

	"cosmic/internal/game/domain"
)

func (s Service) Get(ctx context.Context, id, player string) (*domain.State, error) {
	state, err := s.Games.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !state.HasPlayer(player) {
		return nil, ErrForbidden
	}
	return state, nil
}

func (s Service) History(ctx context.Context, id, player string) ([]*domain.Turn, error) {
	if _, err := s.Get(ctx, id, player); err != nil {
		return nil, err
	}
	return s.Games.History(ctx, id)
}
