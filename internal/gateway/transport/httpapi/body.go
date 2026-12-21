package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"cosmic/api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func decode(r *http.Request, out any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1024))
	dec.DisallowUnknownFields()
	if dec.Decode(out) != nil || dec.Decode(new(any)) != io.EOF {
		return status.Error(codes.InvalidArgument, "invalid body")
	}
	return nil
}

func register(meta api.MetaClient) http.HandlerFunc {
	return handle(func(ctx context.Context, r *http.Request) (proto.Message, error) {
		var name api.Name
		if err := decode(r, &name); err != nil {
			return nil, err
		}
		return meta.Register(ctx, &name)
	})
}

func decodeMove(r *http.Request, in *api.Request) error {
	var body struct{ Action string }
	if err := decode(r, &body); err != nil {
		return err
	}
	in.Action = body.Action
	return nil
}

func playMove(meta api.MetaClient, game api.GameClient) http.HandlerFunc {
	return handle(func(ctx context.Context, r *http.Request) (proto.Message, error) {
		in, err := playerRequest(ctx, r, meta)
		if err != nil {
			return nil, err
		}
		if err := decodeMove(r, in); err != nil {
			return nil, err
		}
		return game.Move(ctx, in)
	})
}
