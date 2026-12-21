package storage

import (
	"context"
	"encoding/json"
	"time"

	"cosmic/internal/lobby/domain"
	"cosmic/internal/lobby/service"

	"github.com/redis/go-redis/v9"
)

type Rooms struct{ Redis *redis.Client }

const ttl = 24 * time.Hour

func (s Rooms) Save(ctx context.Context, r *domain.Room) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.Redis.Set(ctx, "room:"+r.ID, data, ttl).Err()
}

func (s Rooms) Delete(ctx context.Context, id string) error {
	return s.Redis.Del(ctx, "room:"+id).Err()
}

func (s Rooms) Get(ctx context.Context, id string) (*domain.Room, error) {
	return read(ctx, s.Redis, id)
}

func read(ctx context.Context, r redis.Cmdable, id string) (*domain.Room, error) {
	data, err := r.Get(ctx, "room:"+id).Bytes()
	if err == redis.Nil {
		return nil, service.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	room := new(domain.Room)
	return room, json.Unmarshal(data, room)
}
