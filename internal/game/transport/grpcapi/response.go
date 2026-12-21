package grpcapi

import (
	"context"
	"errors"
	"log"

	"cosmic/api"
	"cosmic/internal/game/domain"
	"cosmic/internal/game/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func response(s *domain.State, err error) (*api.State, error) {
	if err != nil {
		return nil, rpcError(err)
	}
	out := &api.State{Id: s.ID, Turn: s.Turn, Price: s.Price, Winner: s.Winner}
	for _, ship := range s.Ships {
		out.Ships = append(out.Ships, &api.Ship{
			Player: ship.Player, Energy: ship.Energy, Signals: ship.Signals,
		})
	}
	return out, nil
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, service.ErrNotFound.Error())
	case errors.Is(err, service.ErrForbidden), errors.Is(err, domain.ErrTurn):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, domain.ErrPlayers), errors.Is(err, domain.ErrAction):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrFinished), errors.Is(err, domain.ErrEnergy):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Print(err)
		return status.Error(codes.Internal, "internal error")
	}
}
