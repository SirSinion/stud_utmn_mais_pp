package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/game/publisher"
	"cosmic/internal/game/service"
	"cosmic/internal/game/storage"
	"cosmic/internal/game/transport/grpcapi"
	"cosmic/internal/game/transport/ws"

	"google.golang.org/grpc"
)

func main() {
	games := storage.Games{DB: app.DB(storage.Schema)}
	game := service.Service{Games: games}
	go publisher.Run(os.Getenv("KAFKA"), games, api.NewLobbyClient(app.Dial("LOBBY")))

	mux := http.NewServeMux()
	mux.Handle("GET /ws/{id}", ws.Handler{Service: game, Redis: app.Redis()})
	socket := http.Server{Addr: ":8081", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { log.Fatal(socket.ListenAndServe()) }()

	server := grpc.NewServer()
	api.RegisterGameServer(server, grpcapi.Server{Service: game})
	app.Serve(server)
}
