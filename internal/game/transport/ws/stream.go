package ws

import (
	"context"
	"time"

	"cosmic/internal/app"
	"cosmic/internal/game/domain"
	"cosmic/internal/game/service"

	"github.com/gorilla/websocket"
)

func (g Handler) stream(ctx context.Context, c *websocket.Conn, id, player, token string, actions <-chan string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := int32(-1)
	state, err := g.Service.Get(ctx, id, player)
	for {
		c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err != nil {
			if !sendError(c, err) {
				return
			}
		} else if state.Turn != last {
			if c.WriteJSON(state) != nil || state.Winner != "" {
				return
			}
			last = state.Turn
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			state, err = g.Service.Get(ctx, id, player)
		case action := <-actions:
			if _, err = app.Authenticate(ctx, g.Redis, token); err != nil {
				return
			}
			state, err = g.Service.Move(ctx, id, player, action)
		}
	}
}

func sendError(c *websocket.Conn, err error) bool {
	switch err {
	case domain.ErrTurn, domain.ErrEnergy, domain.ErrAction, domain.ErrFinished:
		return c.WriteJSON(map[string]string{"error": err.Error()}) == nil
	case service.ErrNotFound, service.ErrForbidden:
		c.WriteJSON(map[string]string{"error": err.Error()})
	}
	return false
}
