package main

import (
	"context"
	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/lobby"
	"cosmic/internal/lobby/storage"
	"cosmic/internal/lobby/transport"
	"google.golang.org/grpc"
)

func main() {
	game := api.NewGameClient(app.Dial("GAME"))
	service := lobby.Service{Rooms: storage.Rooms{Redis: app.Redis()}, StartGame: func(ctx context.Context, r *api.Room) (*api.State, error) { return game.Create(ctx, r) }}
	server := grpc.NewServer()
	api.RegisterLobbyServer(server, transport.Server{Service: service})
	app.Serve(server)
}
