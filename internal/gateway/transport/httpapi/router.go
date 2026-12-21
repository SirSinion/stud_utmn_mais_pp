package httpapi

import (
	"context"
	"net/http"
	"time"

	"cosmic/api"
	"cosmic/internal/gateway/docs"

	"google.golang.org/protobuf/proto"
)

type endpoint func(context.Context, *http.Request) (proto.Message, error)

func handle(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		msg, err := fn(ctx, r)
		reply(w, msg, err)
	}
}

func Router(meta api.MetaClient, lobby api.LobbyClient, game api.GameClient) http.Handler {
	mux := http.NewServeMux()
	docs.Register(mux)
	mux.HandleFunc("POST /players", register(meta))
	mux.HandleFunc("GET /me", session(meta.Profile))
	mux.HandleFunc("GET /leaders", session(meta.Leaders))
	mux.HandleFunc("POST /rooms", authorized(meta, lobby.Create))
	mux.HandleFunc("GET /rooms/{id}", authorized(meta, lobby.Get))
	mux.HandleFunc("POST /rooms/{id}/join", authorized(meta, lobby.Join))
	mux.HandleFunc("POST /rooms/{id}/leave", authorized(meta, lobby.Leave))
	mux.HandleFunc("POST /rooms/{id}/start", authorized(meta, lobby.Start))
	mux.HandleFunc("GET /games/{id}", authorized(meta, game.Get))
	mux.HandleFunc("GET /games/{id}/history", authorized(meta, game.History))
	mux.HandleFunc("POST /games/{id}/moves", playMove(meta, game))
	return mux
}
