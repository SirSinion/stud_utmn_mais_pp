package service

import (
	"context"

	"cosmic/internal/game/domain"
)

func (s Service) Create(ctx context.Context, id string, players []string) (*domain.State, error) {
	state, err := domain.New(id, players)
	if err != nil {
		return nil, err
	}
	if err := s.Games.Create(ctx, state); err != nil {
		return nil, err
	}
	// A retried start may refer to a game already in progress.
	return s.Get(ctx, id, players[0])
}
