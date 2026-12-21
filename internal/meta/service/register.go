package service

import (
	"context"
	"time"

	"cosmic/internal/id"
	"cosmic/internal/meta/domain"
)

const sessionTTL = 24 * time.Hour

func (s Service) Register(ctx context.Context, name string) (*domain.Session, error) {
	player, err := domain.NewPlayer(id.New(), name)
	if err != nil {
		return nil, err
	}
	if err := s.Players.Add(ctx, player); err != nil {
		return nil, err
	}
	token := id.New()
	if err := s.Sessions.Save(ctx, token, player.ID, sessionTTL); err != nil {
		return nil, err
	}
	return &domain.Session{Player: player, Token: token}, nil
}
