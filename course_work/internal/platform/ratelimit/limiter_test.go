package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestMemoryLimiterAllowsUnderLimit(t *testing.T) {
	t.Parallel()

	limiter := NewMemoryLimiter()
	ctx := context.Background()
	window := time.Minute

	for i := 0; i < 3; i++ {
		allowed, _, err := limiter.Allow(ctx, "test:key", 3, window)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
}

func TestMemoryLimiterBlocksOverLimit(t *testing.T) {
	t.Parallel()

	limiter := NewMemoryLimiter()
	ctx := context.Background()
	window := time.Minute

	for i := 0; i < 2; i++ {
		if allowed, _, err := limiter.Allow(ctx, "block:key", 2, window); err != nil || !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	allowed, retryAfter, err := limiter.Allow(ctx, "block:key", 2, window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("expected request to be blocked")
	}
	if retryAfter <= 0 {
		t.Fatal("expected positive retry-after duration")
	}
}

func TestRedisLimiterSetsTTL(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	limiter := NewRedisLimiter(client)
	ctx := context.Background()
	window := time.Minute

	for i := 0; i < 2; i++ {
		allowed, _, err := limiter.Allow(ctx, "ip:1.2.3.4:login", 2, window)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	allowed, _, err := limiter.Allow(ctx, "ip:1.2.3.4:login", 2, window)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("expected request to be blocked")
	}

	ttl := mr.TTL("jobboard:rate:ip:1.2.3.4:login")
	if ttl <= 0 {
		t.Fatalf("expected positive TTL on rate limit key, got %v", ttl)
	}
}

func TestRedisLimiterReturnsErrorWhenRedisUnavailable(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	defer client.Close()

	limiter := NewRedisLimiter(client)
	_, _, err := limiter.Allow(context.Background(), "missing", 1, time.Minute)
	if err == nil {
		t.Fatal("expected redis error")
	}
}
