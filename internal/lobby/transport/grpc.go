package transport

import (
	"context"
	"cosmic/api"
	"cosmic/internal/lobby"
)

type Server struct {
	api.UnimplementedLobbyServer
	Service lobby.Service
}

func (s Server) Create(ctx context.Context, in *api.Request) (*api.Room, error) {
	return s.Service.Create(ctx, in.Player)
}
func (s Server) Get(ctx context.Context, in *api.Request) (*api.Room, error) {
	return s.Service.Rooms.Get(ctx, in.Id)
}
func (s Server) Join(ctx context.Context, in *api.Request) (*api.Room, error) {
	return s.Service.Join(ctx, in.Id, in.Player)
}
func (s Server) Leave(ctx context.Context, in *api.Request) (*api.Room, error) {
	return s.Service.Leave(ctx, in.Id, in.Player)
}
func (s Server) Start(ctx context.Context, in *api.Request) (*api.State, error) {
	return s.Service.Start(ctx, in.Id, in.Player)
}
func (s Server) Close(ctx context.Context, in *api.Request) (*api.Room, error) {
	return &api.Room{Id: in.Id}, s.Service.Rooms.Delete(ctx, in.Id)
}
