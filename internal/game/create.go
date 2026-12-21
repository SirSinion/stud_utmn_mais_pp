package game

import (
	"context"

	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func New(room *api.Room) *api.State {
	s := &api.State{Id: room.Id, Price: 2}
	for _, id := range room.Players {
		s.Ships = append(s.Ships, &api.Ship{Player: id, Energy: 2})
	}
	return s
}

func (s Service) Create(ctx context.Context, r *api.Room) (*api.State, error) {
	if len(r.Players) < 2 || len(r.Players) > 4 {
		return nil, status.Error(codes.InvalidArgument, "need 2–4 players")
	}
	if err := s.Games.Create(ctx, New(r)); err != nil {
		return nil, err
	}
	return s.Get(ctx, r.Id, r.Players[0])
}
