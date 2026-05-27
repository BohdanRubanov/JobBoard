package middleware

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	platformauth "course_work/internal/platform/auth"
)

type failingTokenManager struct{}

func (failingTokenManager) GenerateAccessToken(uuid.UUID, string, uuid.UUID) (string, time.Time, error) {
	return "", time.Time{}, errors.New("not implemented")
}

func (failingTokenManager) ParseAccessToken(string) (*platformauth.Claims, error) {
	return nil, errors.New("invalid token")
}

func (failingTokenManager) GenerateOpaqueToken(int) (string, error) {
	return "", errors.New("not implemented")
}

func TestAuthParserSkipsPublicRoutesWithInvalidAuthorization(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: apperrors.FiberErrorHandler(nil),
	})
	app.Use(AuthParser(failingTokenManager{}, nil))

	handler := func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	}

	app.Get("/api/v1/vacancies", handler)
	app.Get("/api/v1/vacancies/:id", handler)
	app.Post("/api/v1/auth/register", handler)
	app.Post("/api/v1/auth/login", handler)
	app.Post("/api/v1/auth/forgot-password", handler)
	app.Post("/api/v1/auth/reset-password", handler)
	app.Post("/api/v1/auth/verify-email", handler)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/v1/vacancies?limit=3&sort=newest"},
		{method: http.MethodGet, path: "/api/v1/vacancies/11111111-1111-4111-8111-111111111111"},
		{method: http.MethodPost, path: "/api/v1/auth/register"},
		{method: http.MethodPost, path: "/api/v1/auth/login"},
		{method: http.MethodPost, path: "/api/v1/auth/forgot-password"},
		{method: http.MethodPost, path: "/api/v1/auth/reset-password"},
		{method: http.MethodPost, path: "/api/v1/auth/verify-email"},
	} {
		req, err := http.NewRequest(tc.method, tc.path, nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer stale-token")

		resp, err := app.Test(req, int(time.Second.Milliseconds()))
		if err != nil {
			t.Fatalf("%s %s: execute request: %v", tc.method, tc.path, err)
		}
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("%s %s: expected public route to ignore stale authorization, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func TestAuthParserRejectsInvalidAuthorizationOnProtectedRoutes(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: apperrors.FiberErrorHandler(nil),
	})
	app.Use(AuthParser(failingTokenManager{}, nil))
	app.Get("/api/v1/users/me", RequireAuth(), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	req, err := http.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer stale-token")

	resp, err := app.Test(req, int(time.Second.Milliseconds()))
	if err != nil {
		t.Fatalf("execute request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected protected route to reject stale authorization, got %d", resp.StatusCode)
	}
}
