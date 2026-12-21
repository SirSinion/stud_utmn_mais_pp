package main

import (
	"log"
	"net/http"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/gateway/transport/httpapi"
)

func main() {
	meta := api.NewMetaClient(app.Dial("META"))
	lobby := api.NewLobbyClient(app.Dial("LOBBY"))
	game := api.NewGameClient(app.Dial("GAME"))

	server := http.Server{
		Addr:         ":8080",
		Handler:      httpapi.Router(meta, lobby, game),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
