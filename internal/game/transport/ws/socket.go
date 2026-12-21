package ws

import (
	"context"
	"net/http"
	"time"

	"cosmic/internal/app"
	"cosmic/internal/game/service"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	Service service.Service
	Redis   *redis.Client
}

func (g Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "" || origin == "http://localhost:8080" || origin == "http://127.0.0.1:8080"
	}}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(1024)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	var auth struct{ Token string }
	if c.ReadJSON(&auth) != nil {
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	id, err := app.Authenticate(ctx, g.Redis, auth.Token)
	if err != nil {
		return
	}
	gameID := r.PathValue("id")
	actions := readActions(ctx, c, cancel)
	g.stream(ctx, c, gameID, id, auth.Token, actions)
}

func readActions(ctx context.Context, c *websocket.Conn, cancel context.CancelFunc) <-chan string {
	actions := make(chan string)
	go func() {
		defer cancel()
		for {
			c.SetReadDeadline(time.Now().Add(30 * time.Minute))
			var msg struct{ Action string }
			if c.ReadJSON(&msg) != nil {
				return
			}
			select {
			case actions <- msg.Action:
			case <-ctx.Done():
				return
			}
		}
	}()
	return actions
}
