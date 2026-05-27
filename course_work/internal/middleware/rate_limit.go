package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/config"
)

func RateLimit(name string, cfg config.RateLimitConfig, maxRequests int, logger *zap.Logger) fiber.Handler {
	if !cfg.Enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	window := cfg.Window
	if window <= 0 {
		window = time.Minute
	}

	// MVP limiter is intentionally in-process. Replace with Redis or another shared
	// store before running multiple API instances behind a load balancer.
	type bucket struct {
		count     int
		expiresAt time.Time
	}

	var mu sync.Mutex
	buckets := make(map[string]bucket)

	return func(c *fiber.Ctx) error {
		now := time.Now()
		key := name + ":" + c.IP()

		mu.Lock()
		current := buckets[key]
		if current.expiresAt.IsZero() || now.After(current.expiresAt) {
			current = bucket{expiresAt: now.Add(window)}
		}
		current.count++
		buckets[key] = current

		limited := current.count > maxRequests
		for storedKey, storedBucket := range buckets {
			if now.After(storedBucket.expiresAt) {
				delete(buckets, storedKey)
			}
		}
		mu.Unlock()

		if limited {
			logger.Warn("rate limit exceeded",
				zap.String("limiter", name),
				zap.String("ip", c.IP()),
				zap.String("method", c.Method()),
				zap.String("path", c.OriginalURL()),
				zap.String("user_agent", c.Get(fiber.HeaderUserAgent)),
			)

			return apperrors.TooManyRequests("too many requests")
		}

		return c.Next()
	}
}
