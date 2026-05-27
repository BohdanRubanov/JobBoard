package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

func RequireAdmin(adminEmails []string, userRepo domain.UserRepository) fiber.Handler {
	lowerEmails := make(map[string]struct{}, len(adminEmails))
	for _, email := range adminEmails {
		trimmed := strings.TrimSpace(strings.ToLower(email))
		if trimmed != "" {
			lowerEmails[trimmed] = struct{}{}
		}
	}

	return func(c *fiber.Ctx) error {
		if len(lowerEmails) == 0 {
			return apperrors.Forbidden("потрібен доступ адміністратора")
		}

		claims, err := CurrentClaims(c)
		if err != nil {
			return err
		}

		user, err := userRepo.GetByID(c.UserContext(), claims.UserID)
		if err != nil {
			return apperrors.Forbidden("потрібен доступ адміністратора")
		}

		if _, ok := lowerEmails[strings.ToLower(user.Email)]; !ok {
			return apperrors.Forbidden("потрібен доступ адміністратора")
		}

		c.Locals("admin_user", user)
		return c.Next()
	}
}
