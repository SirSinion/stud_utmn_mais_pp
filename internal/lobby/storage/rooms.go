package storage

import (
	"context"
	"encoding/json"
	"time"

	"cosmic/api"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Rooms struct{ Redis *redis.Client }

const ttl = 24 * time.Hour

func (s Rooms) Save(ctx context.Context, r *api.Room) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.Redis.Set(ctx, "room:"+r.Id, data, ttl).Err()
}
func (s Rooms) Delete(ctx context.Context, id string) error {
	return s.Redis.Del(ctx, "room:"+id).Err()
}
func (s Rooms) Get(ctx context.Context, id string) (*api.Room, error) {
	return read(ctx, s.Redis, id)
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
