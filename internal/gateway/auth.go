package gateway

import (
	"context"
	"net/http"
	"strings"

	"cosmic/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type rpc[I, O proto.Message] func(context.Context, I, ...grpc.CallOption) (O, error)

func token(r *http.Request) (*api.Token, error) {
	value, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || value == "" {
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}
	return &api.Token{Token: value}, nil
}

func session[T proto.Message](call rpc[*api.Token, T]) http.HandlerFunc {
	return handle(func(ctx context.Context, r *http.Request) (proto.Message, error) {
		t, err := token(r)
		if err != nil {
			return nil, err
		}
		return call(ctx, t)
	})
}

func authorized[T proto.Message](meta api.MetaClient, call rpc[*api.Request, T], parse ...func(*http.Request, *api.Request) error) http.HandlerFunc {
	return handle(func(ctx context.Context, r *http.Request) (proto.Message, error) {
		t, err := token(r)
		if err != nil {
			return nil, err
		}
		player, err := meta.Profile(ctx, t)
		if err != nil {
			return nil, err
		}
		in := &api.Request{Player: player.Id, Id: r.PathValue("id")}
		for _, read := range parse {
			if err := read(r, in); err != nil {
				return nil, err
			}
		}
		return call(ctx, in)
	})
}
