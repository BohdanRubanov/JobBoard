package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// fixedWindowScript atomically increments a counter and sets TTL on first hit.
var fixedWindowScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
end
local ttl = redis.call('PTTL', KEYS[1])
if count > tonumber(ARGV[1]) then
  return {0, ttl}
end
return {1, ttl}
`)

type RedisLimiter struct {
	client *redis.Client
	prefix string
}

func NewRedisLimiter(client *redis.Client) *RedisLimiter {
	return &RedisLimiter{client: client, prefix: "jobboard:rate:"}
}

func (r *RedisLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	if window <= 0 {
		window = time.Minute
	}

	fullKey := r.prefix + key
	windowMS := window.Milliseconds()
	if windowMS < 1 {
		windowMS = 1
	}

	result, err := fixedWindowScript.Run(ctx, r.client, []string{fullKey}, limit, windowMS).Int64Slice()
	if err != nil {
		return true, 0, fmt.Errorf("redis rate limit: %w", err)
	}
	if len(result) != 2 {
		return true, 0, fmt.Errorf("redis rate limit: unexpected script result")
	}

	allowed := result[0] == 1
	retryAfter := time.Duration(result[1]) * time.Millisecond
	if retryAfter < 0 {
		retryAfter = window
	}
	if !allowed && retryAfter <= 0 {
		retryAfter = window
	}

	return allowed, retryAfter, nil
}
