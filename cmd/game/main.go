package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/game"
	"cosmic/internal/game/publisher"
	"cosmic/internal/game/storage"
	"cosmic/internal/game/transport"
	"google.golang.org/grpc"
)

func main() {
	games := storage.Games{DB: app.DB(storage.Schema)}
	handler := transport.Server{Service: game.Service{Games: games}}
	go publisher.Run(os.Getenv("KAFKA"), games, api.NewLobbyClient(app.Dial("LOBBY")))
	mux := http.NewServeMux()
	mux.Handle("GET /ws/{id}", transport.Socket{Server: handler, Redis: app.Redis()})
	ws := http.Server{Addr: ":8081", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { log.Fatal(ws.ListenAndServe()) }()
	server := grpc.NewServer()
	api.RegisterGameServer(server, handler)
	app.Serve(server)
}
