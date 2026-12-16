package lobby

import (
	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"slices"
)

func join(r *api.Room, player string) error {
	if slices.Contains(r.Players, player) {
		return nil
	}
	if r.Started || len(r.Players) >= 4 {
		return status.Error(codes.FailedPrecondition, "room closed or full")
	}
	r.Players = append(r.Players, player)
	return nil
}

// The first remaining player becomes host.
func leave(r *api.Room, player string) error {
	if r.Started {
		return status.Error(codes.FailedPrecondition, "game already started")
	}
	i := slices.Index(r.Players, player)
	if i < 0 {
		return status.Error(codes.PermissionDenied, "players only")
	}
	r.Players = slices.Delete(r.Players, i, i+1)
	return nil
}
func start(r *api.Room, player string) error {
	if len(r.Players) == 0 || r.Players[0] != player {
		return status.Error(codes.PermissionDenied, "host only")
	}
	if len(r.Players) < 2 {
		return status.Error(codes.FailedPrecondition, "need two players")
	}
	r.Started = true
	return nil
}
