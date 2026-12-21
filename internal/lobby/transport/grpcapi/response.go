package grpcapi

import (
	"log"

	"cosmic/api"
	"cosmic/internal/lobby/domain"
	"cosmic/internal/lobby/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func response(room *domain.Room, err error) (*api.Room, error) {
	if err != nil {
		return nil, rpcError(err)
	}
	return &api.Room{Id: room.ID, Players: room.Players, Started: room.Started}, nil
}

func rpcError(err error) error {
	switch err {
	case service.ErrNotFound:
		return status.Error(codes.NotFound, err.Error())
	case service.ErrConflict:
		return status.Error(codes.Aborted, err.Error())
	case domain.ErrMember, domain.ErrHost:
		return status.Error(codes.PermissionDenied, err.Error())
	case domain.ErrStarted, domain.ErrClosed, domain.ErrTooFew:
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		log.Print(err)
		return status.Error(codes.Internal, "internal error")
	}
}
