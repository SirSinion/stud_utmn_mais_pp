package meta

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"cosmic/api"
	"cosmic/internal/app"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s Service) Register(ctx context.Context, name string) (*api.Session, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsRune(name, 0) || utf8.RuneCountInString(name) > 32 {
		return nil, status.Error(codes.InvalidArgument, "name must contain 1–32 characters")
	}
	player := &api.Player{Id: app.ID(), Name: name}
	if err := s.Players.Add(ctx, player); err != nil {
		return nil, err
	}
	token := app.ID()
	if err := s.Sessions.Save(ctx, token, player.Id, 24*time.Hour); err != nil {
		return nil, err
	}
	return &api.Session{Player: player, Token: token}, nil
}
