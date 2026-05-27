package middleware

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/config"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/platform/ratelimit"
)

const rateLimitMessage = "Занадто багато запитів. Спробуйте пізніше."

// RateLimitHandlers groups route-specific rate limit middleware.
type RateLimitHandlers struct {
	Login              fiber.Handler
	Register           fiber.Handler
	ResendVerification fiber.Handler
	TwoFactorVerify    fiber.Handler
	AuthGeneral        fiber.Handler
	Public             fiber.Handler
	FileUpload         fiber.Handler
}

func NewRateLimitHandlers(limiter ratelimit.Limiter, cfg config.RateLimitConfig, logger *zap.Logger) RateLimitHandlers {
	pass := func(c *fiber.Ctx) error { return c.Next() }
	if !cfg.Enabled || limiter == nil {
		return RateLimitHandlers{
			Login:              pass,
			Register:           pass,
			ResendVerification: pass,
			TwoFactorVerify:    pass,
			AuthGeneral:        pass,
			Public:             pass,
			FileUpload:         pass,
		}
	}

	return RateLimitHandlers{
		Login: rateLimit(limiter, logger, cfg.LoginMaxRequests, cfg.LoginWindow, loginKeys),
		Register: rateLimit(limiter, logger, cfg.RegisterMaxRequests, cfg.RegisterWindow, func(c *fiber.Ctx) []string {
			return []string{"rate:register:ip:" + c.IP()}
		}),
		ResendVerification: rateLimit(limiter, logger, cfg.ResendVerificationMaxRequests, cfg.ResendVerificationWindow, resendVerificationKeys),
		TwoFactorVerify:    rateLimit(limiter, logger, cfg.TwoFactorMaxRequests, cfg.TwoFactorWindow, twoFactorKeys),
		AuthGeneral: rateLimit(limiter, logger, cfg.AuthMaxRequests, cfg.AuthWindow, func(c *fiber.Ctx) []string {
			return []string{"rate:auth:ip:" + c.IP()}
		}),
		Public: rateLimit(limiter, logger, cfg.PublicMaxRequests, cfg.PublicWindow, func(c *fiber.Ctx) []string {
			return []string{"rate:ip:" + c.IP() + ":public"}
		}),
		FileUpload: rateLimit(limiter, logger, cfg.FileUploadMaxRequests, cfg.FileUploadWindow, fileUploadKeys),
	}
}

type keyBuilder func(c *fiber.Ctx) []string

func rateLimit(limiter ratelimit.Limiter, logger *zap.Logger, maxRequests int, window time.Duration, keys keyBuilder) fiber.Handler {
	if maxRequests <= 0 {
		return func(c *fiber.Ctx) error { return c.Next() }
	}

	return func(c *fiber.Ctx) error {
		for _, key := range keys(c) {
			allowed, retryAfter, err := limiter.Allow(c.UserContext(), key, maxRequests, window)
			if err != nil {
				logger.Warn("rate limiter store error, allowing request",
					zap.Error(err),
					zap.String("key", key),
					zap.String("path", c.OriginalURL()),
				)
				continue
			}
			if !allowed {
				logger.Warn("rate limit exceeded",
					zap.String("key", key),
					zap.String("ip", c.IP()),
					zap.String("method", c.Method()),
					zap.String("path", c.OriginalURL()),
				)
				return respondRateLimited(c, retryAfter)
			}
		}
		return c.Next()
	}
}

func respondRateLimited(c *fiber.Ctx, retryAfter time.Duration) error {
	if retryAfter > 0 {
		secs := int(retryAfter.Seconds())
		if secs < 1 {
			secs = 1
		}
		c.Set("Retry-After", strconv.Itoa(secs))
	}
	return apperrors.TooManyRequests(rateLimitMessage)
}

func loginKeys(c *fiber.Ctx) []string {
	keys := []string{"rate:login:ip:" + c.IP()}
	if email := parseJSONEmail(c); email != "" {
		keys = append(keys, "rate:login:email:"+email)
	}
	return keys
}

func twoFactorKeys(c *fiber.Ctx) []string {
	keys := []string{"rate:2fa:ip:" + c.IP()}
	var body struct {
		TempToken string `json:"temp_token"`
	}
	if err := json.Unmarshal(c.Body(), &body); err == nil {
		token := strings.TrimSpace(body.TempToken)
		if token != "" {
			keys = append(keys, "rate:2fa:token:"+token)
		}
	}
	return keys
}

func resendVerificationKeys(c *fiber.Ctx) []string {
	if claims, ok := c.Locals(AuthClaimsContextKey).(*platformauth.Claims); ok && claims != nil {
		return []string{"rate:email-verification:user:" + claims.UserID.String()}
	}
	return []string{"rate:email-verification:ip:" + c.IP()}
}

func fileUploadKeys(c *fiber.Ctx) []string {
	if claims, ok := c.Locals(AuthClaimsContextKey).(*platformauth.Claims); ok && claims != nil {
		return []string{"rate:user:" + claims.UserID.String() + ":file-upload"}
	}
	return []string{"rate:file-upload:ip:" + c.IP()}
}

func parseJSONEmail(c *fiber.Ctx) string {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return ""
	}
	return normalizeEmail(body.Email)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
