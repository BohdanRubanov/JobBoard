package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/config"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/platform/ratelimit"
)

func TestLoginRateLimitBlocksAfterThreshold(t *testing.T) {
	t.Parallel()

	cfg := config.RateLimitConfig{
		Enabled:          true,
		LoginMaxRequests: 2,
		LoginWindow:      time.Minute,
	}
	handlers := NewRateLimitHandlers(ratelimit.NewMemoryLimiter(), cfg, zap.NewNop())

	app := fiber.New(fiber.Config{ErrorHandler: apperrors.FiberErrorHandler(zap.NewNop())})
	app.Post("/login", handlers.Login, func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	body := `{"email":"user@example.com","password":"secret"}`
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("request %d: expected 200, got %d", i+1, resp.StatusCode)
		}
	}

	req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("blocked request: %v", err)
	}
	if resp.StatusCode != 429 {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestResendVerificationRateLimitUsesUserID(t *testing.T) {
	t.Parallel()

	cfg := config.RateLimitConfig{
		Enabled:                       true,
		ResendVerificationMaxRequests: 1,
		ResendVerificationWindow:      time.Minute,
	}
	handlers := NewRateLimitHandlers(ratelimit.NewMemoryLimiter(), cfg, zap.NewNop())
	userID := uuid.New()

	app := fiber.New(fiber.Config{ErrorHandler: apperrors.FiberErrorHandler(zap.NewNop())})
	app.Post("/resend", handlers.ResendVerification, func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	app = fiber.New(fiber.Config{ErrorHandler: apperrors.FiberErrorHandler(zap.NewNop())})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(AuthClaimsContextKey, &platformauth.Claims{UserID: userID})
		return c.Next()
	})
	app.Post("/resend", handlers.ResendVerification, func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	resp, err := app.Test(httptest.NewRequest("POST", "/resend", nil))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("first request: status=%d err=%v", resp.StatusCode, err)
	}

	resp, err = app.Test(httptest.NewRequest("POST", "/resend", nil))
	if err != nil {
		t.Fatalf("second request: %v", err)
	}
	if resp.StatusCode != 429 {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}
}
