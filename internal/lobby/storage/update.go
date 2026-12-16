package storage

import (
	"context"
	"encoding/json"

	"cosmic/api"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (l Rooms) Update(ctx context.Context, id string, change func(*api.Room) error) (*api.Room, error) {
	key := "room:" + id
	var room *api.Room
	for tries := 0; tries < 6; tries++ {
		err := l.Redis.Watch(ctx, func(tx *redis.Tx) error {
			var err error
			room, err = read(ctx, tx, id)
			if err != nil {
				return err
			}
			if err = change(room); err != nil {
				return err
			}
			data, err := json.Marshal(room)
			if err != nil {
				return err
			}
			_, err = tx.TxPipelined(ctx, func(p redis.Pipeliner) error {
				if len(room.Players) == 0 {
					return p.Del(ctx, key).Err()
				}
				return p.Set(ctx, key, data, ttl).Err()
			})
			return err
		}, key)
		if err != redis.TxFailedErr {
			return room, err
		}
	}
	return nil, status.Error(codes.Aborted, "retry room update")
}
