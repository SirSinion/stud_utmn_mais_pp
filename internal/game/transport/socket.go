package transport

import (
	"context"
	"net/http"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

type Socket struct {
	Server
	Redis *redis.Client
}

func (g Socket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	var auth api.Token
	if c.ReadJSON(&auth) != nil {
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	id, err := app.Authenticate(ctx, g.Redis, auth.Token)
	if err != nil {
		return
	}
	req := &api.Request{Id: r.PathValue("id"), Player: id}
	actions := readActions(ctx, c, cancel)
	g.stream(ctx, c, req, auth.Token, actions)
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

func (g Socket) stream(ctx context.Context, c *websocket.Conn, req *api.Request, token string, actions <-chan string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := int32(-1)
	state, err := g.Get(ctx, req)
	for {
		c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err != nil {
			st := status.Convert(err)
			if st.Code() == codes.Unknown || c.WriteJSON(map[string]string{"error": st.Message()}) != nil || last < 0 {
				return
			}
		} else if state.Turn != last {
			data, _ := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(state)
			if c.WriteMessage(websocket.TextMessage, data) != nil || state.Winner != "" {
				return
			}
			last = state.Turn
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			state, err = g.Get(ctx, req)
		case req.Action = <-actions:
			if _, err = app.Authenticate(ctx, g.Redis, token); err != nil {
				return
			}
			state, err = g.Move(ctx, req)
		}
	}
}
