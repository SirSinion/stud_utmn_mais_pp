package lobby

import (
	"context"
	"cosmic/api"
	"cosmic/internal/app"
)

type Rooms interface {
	Save(context.Context, *api.Room) error
	Get(context.Context, string) (*api.Room, error)
	Update(context.Context, string, func(*api.Room) error) (*api.Room, error)
	Delete(context.Context, string) error
}
type Service struct {
	Rooms     Rooms
	StartGame func(context.Context, *api.Room) (*api.State, error)
}

func (s Service) Create(ctx context.Context, player string) (*api.Room, error) {
	r := &api.Room{Id: app.ID(), Players: []string{player}}
	return r, s.Rooms.Save(ctx, r)
}

func (s Service) Start(ctx context.Context, id, player string) (*api.State, error) {
	room, err := s.Rooms.Update(ctx, id, func(r *api.Room) error { return start(r, player) })
	if err != nil {
		return nil, err
	}
	return s.StartGame(ctx, room)
}
func (s Service) Join(ctx context.Context, id, player string) (*api.Room, error) {
	return s.Rooms.Update(ctx, id, func(r *api.Room) error { return join(r, player) })
}
func (s Service) Leave(ctx context.Context, id, player string) (*api.Room, error) {
	return s.Rooms.Update(ctx, id, func(r *api.Room) error { return leave(r, player) })
}
