package transport

import (
	"context"
	"cosmic/api"
	"cosmic/internal/meta"
)

type Server struct {
	api.UnimplementedMetaServer
	Service meta.Service
}

func (s Server) Register(ctx context.Context, in *api.Name) (*api.Session, error) {
	return s.Service.Register(ctx, in.Name)
}
func (s Server) Profile(ctx context.Context, in *api.Token) (*api.Player, error) {
	return s.Service.Profile(ctx, in.Token)
}
func (s Server) Leaders(ctx context.Context, in *api.Token) (*api.Ranking, error) {
	players, err := s.Service.Leaders(ctx, in.Token)
	return &api.Ranking{Players: players}, err
}
