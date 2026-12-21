package repository

import (
	"context"
	"github.com/redis/go-redis/v9"
)

func NewRatelimitRepo(redis *redis.Client) *RatelimitRepo {
	return &RatelimitRepo{
		redis: redis,
	}
}

type RatelimitRepo struct {
	redis *redis.Client

	script *redis.Script
}

func (r *RatelimitRepo) LoadRateLimitScript(ctx context.Context, scriptContent string) error {
	r.script = redis.NewScript(scriptContent)
	return r.script.Load(ctx, r.redis).Err()
}

func (r *RatelimitRepo) Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	result, err := r.script.Run(ctx, r.redis, []string{key}, limit, windowSeconds).Result()
	if err != nil {
		return false, err
	}

	allowed, ok := result.(int64)
	if !ok {
		return false, nil
	}

	return allowed == 1, nil
}
