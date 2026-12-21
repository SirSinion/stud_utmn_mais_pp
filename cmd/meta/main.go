package main

import (
	"os"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/meta/consumer"
	"cosmic/internal/meta/service"
	"cosmic/internal/meta/storage"
	"cosmic/internal/meta/transport/grpcapi"

	"google.golang.org/grpc"
)

func main() {
	players := storage.Players{DB: app.DB(storage.Schema)}
	profiles := service.Service{Players: players, Sessions: storage.Sessions{Redis: app.Redis()}}
	go consumer.Run(os.Getenv("KAFKA"), players.RecordWin)
	server := grpc.NewServer()
	api.RegisterMetaServer(server, grpcapi.Server{Service: profiles})
	app.Serve(server)
}
