package ratelimit

import (
	"context"
	"time"
)

// Limiter tracks request counts in a shared store (Redis) or in-process fallback.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter time.Duration, err error)
}
