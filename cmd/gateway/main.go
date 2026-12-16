package main

import (
	"log"
	"net/http"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/gateway"
)

func main() {
	router := gateway.Router(api.NewMetaClient(app.Dial("META")), api.NewLobbyClient(app.Dial("LOBBY")), api.NewGameClient(app.Dial("GAME")))
	server := http.Server{Addr: ":8080", Handler: router, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
