package service

import (
	"context"
	"time"

	"cosmic/internal/meta/domain"
)

type Players interface {
	Add(context.Context, *domain.Player) error
	Get(context.Context, string) (*domain.Player, error)
	Top(context.Context, int) ([]*domain.Player, error)
}

type Sessions interface {
	Save(context.Context, string, string, time.Duration) error
	Identify(context.Context, string) (string, error)
}

type Service struct {
	Players  Players
	Sessions Sessions
}

func (s Service) Profile(ctx context.Context, token string) (*domain.Player, error) {
	id, err := s.Sessions.Identify(ctx, token)
	if err != nil {
		return nil, err
	}
	return s.Players.Get(ctx, id)
}

func (s Service) Leaders(ctx context.Context, token string) ([]*domain.Player, error) {
	if _, err := s.Sessions.Identify(ctx, token); err != nil {
		return nil, err
	}
	return s.Players.Top(ctx, 10)
}
