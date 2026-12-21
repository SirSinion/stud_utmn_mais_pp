package service

import (
	"context"
	"errors"

	"cosmic/internal/id"
	"cosmic/internal/lobby/domain"
)

var (
	ErrNotFound = errors.New("room not found")
	ErrConflict = errors.New("retry room update")
)

type Rooms interface {
	Save(context.Context, *domain.Room) error
	Get(context.Context, string) (*domain.Room, error)
	Update(context.Context, string, func(*domain.Room) error) (*domain.Room, error)
	Delete(context.Context, string) error
}

type Service struct{ Rooms Rooms }

func (s Service) Create(ctx context.Context, player string) (*domain.Room, error) {
	room := &domain.Room{ID: id.New(), Players: []string{player}}
	return room, s.Rooms.Save(ctx, room)
}

func (s Service) Get(ctx context.Context, id string) (*domain.Room, error) {
	return s.Rooms.Get(ctx, id)
}

func (s Service) Close(ctx context.Context, id string) error {
	return s.Rooms.Delete(ctx, id)
}
