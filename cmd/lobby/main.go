package main

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type lobby struct {
	api.UnimplementedLobbyServer
	redis *redis.Client
	game  api.GameClient
}

const ttl = 24 * time.Hour

func (l *lobby) Create(ctx context.Context, in *api.Request) (*api.Room, error) {
	room := &api.Room{Id: app.ID(), Players: []string{in.Player}}
	data, _ := json.Marshal(room)
	return room, l.redis.Set(ctx, "room:"+room.Id, data, ttl).Err()
}

func read(ctx context.Context, r redis.Cmdable, id string) (*api.Room, error) {
	data, err := r.Get(ctx, "room:"+id).Bytes()
	if err == redis.Nil {
		return nil, status.Error(codes.NotFound, "room not found")
	}
	if err != nil {
		return nil, err
	}
	room := new(api.Room)
	return room, json.Unmarshal(data, room)
}

func (l *lobby) Get(ctx context.Context, in *api.Request) (*api.Room, error) {
	return read(ctx, l.redis, in.Id)
}

func (l *lobby) update(ctx context.Context, id string, change func(*api.Room) error) (*api.Room, error) {
	key := "room:" + id
	var room *api.Room
	for tries := 0; tries < 6; tries++ {
		err := l.redis.Watch(ctx, func(tx *redis.Tx) error {
			var err error
			room, err = read(ctx, tx, id)
			if err != nil {
				return err
			}
			if err = change(room); err != nil {
				return err
			}
			data, _ := json.Marshal(room)
			_, err = tx.TxPipelined(ctx, func(p redis.Pipeliner) error { return p.Set(ctx, key, data, ttl).Err() })
			return err
		}, key)
		if err != redis.TxFailedErr {
			return room, err
		}
	}
	return nil, status.Error(codes.Aborted, "retry room update")
}

func (l *lobby) Join(ctx context.Context, in *api.Request) (*api.Room, error) {
	return l.update(ctx, in.Id, func(r *api.Room) error {
		if slices.Contains(r.Players, in.Player) {
			return nil
		}
		if r.Started || len(r.Players) >= 4 {
			return status.Error(codes.FailedPrecondition, "room closed or full")
		}
		r.Players = append(r.Players, in.Player)
		return nil
	})
}

func (l *lobby) Start(ctx context.Context, in *api.Request) (*api.State, error) {
	room, err := l.update(ctx, in.Id, func(r *api.Room) error {
		if r.Players[0] != in.Player {
			return status.Error(codes.PermissionDenied, "host only")
		}
		if len(r.Players) < 2 {
			return status.Error(codes.FailedPrecondition, "need two players")
		}
		r.Started = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	return l.game.Create(ctx, room)
}

func (l *lobby) Close(ctx context.Context, in *api.Request) (*api.Room, error) {
	return &api.Room{Id: in.Id}, l.redis.Del(ctx, "room:"+in.Id).Err()
}

func main() {
	s := grpc.NewServer()
	api.RegisterLobbyServer(s, &lobby{redis: app.Redis(), game: api.NewGameClient(app.Dial("GAME"))})
	app.Serve(s)
}
