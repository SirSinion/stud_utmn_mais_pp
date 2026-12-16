package main

import (
	"os"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/meta"
	"cosmic/internal/meta/consumer"
	"cosmic/internal/meta/storage"
	"cosmic/internal/meta/transport"
	"google.golang.org/grpc"
)

func main() {
	players := storage.Players{DB: app.DB(storage.Schema)}
	service := meta.Service{Players: players, Sessions: storage.Sessions{Redis: app.Redis()}}
	go consumer.Run(os.Getenv("KAFKA"), players.RecordWin)
	server := grpc.NewServer()
	api.RegisterMetaServer(server, transport.Server{Service: service})
	app.Serve(server)
}
