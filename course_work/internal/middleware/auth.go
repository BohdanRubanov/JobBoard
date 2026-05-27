package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

const AuthClaimsContextKey = "auth_claims"

func AuthParser(tokenManager platformauth.TokenManager, sessionRepo domain.SessionRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if isPublicAuthOptionalRoute(c) {
			return c.Next()
		}

		authorization := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if authorization == "" || tokenManager == nil {
			return c.Next()
		}

		parts := strings.SplitN(authorization, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return apperrors.Unauthorized("invalid authorization header")
		}

		claims, err := tokenManager.ParseAccessToken(parts[1])
		if err != nil {
			return apperrors.Unauthorized("invalid access token")
		}

		if sessionRepo != nil {
			session, err := sessionRepo.GetByID(c.UserContext(), claims.SessionID)
			if err != nil {
				return apperrors.Unauthorized("session is invalid")
			}

			if session.UserID != claims.UserID || session.RevokedAt != nil || session.ExpiresAt.Before(time.Now()) {
				return apperrors.Unauthorized("session is invalid")
			}

			c.Locals("auth_session", session)
		}

		c.Locals(AuthClaimsContextKey, claims)

		return c.Next()
	}
}

func isPublicAuthOptionalRoute(c *fiber.Ctx) bool {
	path := strings.TrimRight(c.Path(), "/")
	if path == "" {
		path = "/"
	}

	switch c.Method() {
	case fiber.MethodGet:
		if path == "/api/v1/vacancies" {
			return true
		}

		const vacancyPrefix = "/api/v1/vacancies/"
		if strings.HasPrefix(path, vacancyPrefix) {
			id := strings.TrimPrefix(path, vacancyPrefix)
			return id != "" && !strings.Contains(id, "/")
		}
	case fiber.MethodPost:
		switch path {
		case "/api/v1/auth/register",
			"/api/v1/auth/login",
			"/api/v1/auth/refresh",
			"/api/v1/auth/forgot-password",
			"/api/v1/auth/reset-password",
			"/api/v1/auth/verify-email":
			return true
		}
	}

	return false
}

func RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if _, ok := c.Locals(AuthClaimsContextKey).(*platformauth.Claims); !ok {
			return apperrors.Unauthorized("authentication required")
		}

		return c.Next()
	}
}

func RequireRoles(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, err := CurrentClaims(c)
		if err != nil {
			return err
		}

		for _, role := range roles {
			if claims.Role == role {
				return c.Next()
			}
		}

		return apperrors.Forbidden("insufficient permissions")
	}
}

func CurrentClaims(c *fiber.Ctx) (*platformauth.Claims, error) {
	claims, ok := c.Locals(AuthClaimsContextKey).(*platformauth.Claims)
	if !ok || claims == nil {
		return nil, apperrors.Unauthorized("authentication required")
	}

	return claims, nil
}
