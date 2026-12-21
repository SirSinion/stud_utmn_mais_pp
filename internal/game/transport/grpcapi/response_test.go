package grpcapi

import (
	"errors"
	"testing"

	"cosmic/internal/game/domain"
	"cosmic/internal/game/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRPCError(t *testing.T) {
	for err, want := range map[error]codes.Code{
		service.ErrNotFound:  codes.NotFound,
		service.ErrForbidden: codes.PermissionDenied,
		domain.ErrTurn:       codes.PermissionDenied,
		domain.ErrAction:     codes.InvalidArgument,
		domain.ErrPlayers:    codes.InvalidArgument,
		domain.ErrFinished:   codes.FailedPrecondition,
		domain.ErrEnergy:     codes.FailedPrecondition,
	} {
		if got := status.Code(rpcError(err)); got != want {
			t.Errorf("%v: got %v, want %v", err, got, want)
		}
	}
}

func TestStorageErrorIsPrivate(t *testing.T) {
	_, err := response(nil, errors.New("private database details"))
	st := status.Convert(err)
	if st.Code() != codes.Internal || st.Message() != "internal error" {
		t.Fatal(err)
	}
}
