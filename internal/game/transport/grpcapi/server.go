package grpcapi

import (
	"context"

	"cosmic/api"
	"cosmic/internal/game/service"
)

type Server struct {
	api.UnimplementedGameServer
	Service service.Service
}

func (s Server) Create(ctx context.Context, r *api.Room) (*api.State, error) {
	return response(s.Service.Create(ctx, r.Id, r.Players))
}

func (s Server) Get(ctx context.Context, in *api.Request) (*api.State, error) {
	return response(s.Service.Get(ctx, in.Id, in.Player))
}

func (s Server) Move(ctx context.Context, in *api.Request) (*api.State, error) {
	return response(s.Service.Move(ctx, in.Id, in.Player, in.Action))
}

func (s Server) History(ctx context.Context, in *api.Request) (*api.HistoryPage, error) {
	turns, err := s.Service.History(ctx, in.Id, in.Player)
	if err != nil {
		return nil, rpcError(err)
	}
	page := &api.HistoryPage{}
	for _, t := range turns {
		page.Turns = append(page.Turns, &api.Turn{
			Number: t.Number, Player: t.Player, Action: t.Action, Energy: t.Energy, Signals: t.Signals,
		})
	}
	return page, nil
}
