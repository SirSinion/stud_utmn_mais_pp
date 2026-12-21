package service

import (
	"context"
	"cosmic/internal/lobby/domain"
)

func (s Service) Join(ctx context.Context, id, player string) (*domain.Room, error) {
	return s.Rooms.Update(ctx, id, func(r *domain.Room) error {
		return r.Join(player)
	})
}

func (s Service) Leave(ctx context.Context, id, player string) (*domain.Room, error) {
	return s.Rooms.Update(ctx, id, func(r *domain.Room) error {
		return r.Leave(player)
	})
}

func (s Service) Start(ctx context.Context, id, player string) (*domain.Room, error) {
	return s.Rooms.Update(ctx, id, func(r *domain.Room) error {
		return r.Start(player)
	})
}
