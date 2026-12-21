package main

import (
	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/lobby/service"
	"cosmic/internal/lobby/storage"
	"cosmic/internal/lobby/transport/grpcapi"

	"google.golang.org/grpc"
)

func main() {
	rooms := storage.Rooms{Redis: app.Redis()}
	server := grpc.NewServer()
	api.RegisterLobbyServer(server, grpcapi.Server{
		Service: service.Service{Rooms: rooms},
		Game:    api.NewGameClient(app.Dial("GAME")),
	})
	app.Serve(server)
}
