package storage

import (
	"context"
	"time"

	"cosmic/internal/app"

	"github.com/redis/go-redis/v9"
)

type Sessions struct{ Redis *redis.Client }

func (s Sessions) Save(ctx context.Context, token, id string, ttl time.Duration) error {
	return s.Redis.Set(ctx, "session:"+token, id, ttl).Err()
}

func (s Sessions) Identify(ctx context.Context, token string) (string, error) {
	return app.Authenticate(ctx, s.Redis, token)
}
