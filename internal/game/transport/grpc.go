package transport

import (
	"context"
	"cosmic/api"
	"cosmic/internal/game"
)

type Server struct {
	api.UnimplementedGameServer
	Service game.Service
}

func (s Server) Create(ctx context.Context, r *api.Room) (*api.State, error) {
	return s.Service.Create(ctx, r)
}
func (s Server) Get(ctx context.Context, in *api.Request) (*api.State, error) {
	return s.Service.Get(ctx, in.Id, in.Player)
}
func (s Server) Move(ctx context.Context, in *api.Request) (*api.State, error) {
	return s.Service.Move(ctx, in.Id, in.Player, in.Action)
}
func (s Server) History(ctx context.Context, in *api.Request) (*api.HistoryPage, error) {
	turns, err := s.Service.History(ctx, in.Id, in.Player)
	return &api.HistoryPage{Turns: turns}, err
}
