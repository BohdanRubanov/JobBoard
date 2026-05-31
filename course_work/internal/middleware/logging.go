package middleware

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	platformauth "course_work/internal/platform/auth"
)

func Logging(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		startedAt := time.Now()
		err := c.Next()
		duration := time.Since(startedAt)
		status := c.Response().StatusCode()
		if err != nil {
			status = statusFromError(err)
		}

		fields := []zap.Field{
			zap.String("request_id", RequestIDFromContext(c.UserContext())),
			zap.String("method", c.Method()),
			zap.String("path", c.OriginalURL()),
			zap.Int("status", status),
			zap.Int64("duration_ms", duration.Milliseconds()),
			zap.String("ip", c.IP()),
			zap.String("user_agent", c.Get(fiber.HeaderUserAgent)),
		}

		if claims, ok := c.Locals(AuthClaimsContextKey).(*platformauth.Claims); ok && claims != nil {
			fields = append(fields,
				zap.String("user_id", claims.UserID.String()),
				zap.String("session_id", claims.SessionID.String()),
				zap.String("role", claims.Role),
			)
		}

		if err != nil || status >= fiber.StatusInternalServerError {
			if err != nil {
				fields = append(fields, zap.Error(err))
			}
			logger.Error("request completed with error", fields...)
			return err
		}

		logger.Info("request completed", fields...)
		return nil
	}
}

func statusFromError(err error) int {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code
	}

	return fiber.StatusInternalServerError
}
