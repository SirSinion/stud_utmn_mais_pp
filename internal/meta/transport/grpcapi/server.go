package grpcapi

import (
	"context"
	"log"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/meta/domain"
	"cosmic/internal/meta/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	api.UnimplementedMetaServer
	Service service.Service
}

func (s Server) Register(ctx context.Context, in *api.Name) (*api.Session, error) {
	session, err := s.Service.Register(ctx, in.Name)

	if err != nil {
		return nil, rpcError(err)
	}
	return &api.Session{Token: session.Token, Player: player(session.Player)}, nil
}

func (s Server) Profile(ctx context.Context, in *api.Token) (*api.Player, error) {
	p, err := s.Service.Profile(ctx, in.Token)
	if err != nil {
		return nil, rpcError(err)
	}
	return player(p), nil
}

func (s Server) Leaders(ctx context.Context, in *api.Token) (*api.Ranking, error) {
	players, err := s.Service.Leaders(ctx, in.Token)
	if err != nil {
		return nil, rpcError(err)
	}
	ranking := &api.Ranking{}
	for _, p := range players {
		ranking.Players = append(ranking.Players, player(p))
	}
	return ranking, nil
}

func player(p *domain.Player) *api.Player {
	return &api.Player{Id: p.ID, Name: p.Name, Wins: p.Wins}
}

func rpcError(err error) error {
	switch err {
	case domain.ErrName:
		return status.Error(codes.InvalidArgument, err.Error())
	case app.ErrInvalidSession:
		return status.Error(codes.Unauthenticated, err.Error())
	default:
		log.Print(err)
		return status.Error(codes.Internal, "internal error")
	}
}
