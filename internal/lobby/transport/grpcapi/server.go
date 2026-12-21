package grpcapi

import (
	"context"

	"cosmic/api"
	"cosmic/internal/lobby/service"
)

type Server struct {
	api.UnimplementedLobbyServer
	Service service.Service
	Game    api.GameClient
}

func (s Server) Create(ctx context.Context, in *api.Request) (*api.Room, error) {
	return response(s.Service.Create(ctx, in.Player))
}

func (s Server) Get(ctx context.Context, in *api.Request) (*api.Room, error) {
	return response(s.Service.Get(ctx, in.Id))
}

func (s Server) Join(ctx context.Context, in *api.Request) (*api.Room, error) {
	return response(s.Service.Join(ctx, in.Id, in.Player))
}

func (s Server) Leave(ctx context.Context, in *api.Request) (*api.Room, error) {
	return response(s.Service.Leave(ctx, in.Id, in.Player))
}

func (s Server) Start(ctx context.Context, in *api.Request) (*api.State, error) {
	room, err := response(s.Service.Start(ctx, in.Id, in.Player))
	if err != nil {
		return nil, err
	}
	return s.Game.Create(ctx, room)
}

func (s Server) Close(ctx context.Context, in *api.Request) (*api.Room, error) {
	if err := s.Service.Close(ctx, in.Id); err != nil {
		return nil, rpcError(err)
	}
	return &api.Room{Id: in.Id}, nil
}
