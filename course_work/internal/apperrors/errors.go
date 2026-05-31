package apperrors

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"course_work/internal/transport/http/dto"
)

type AppError struct {
	Code    string
	Message string
	Status  int
	Details any
	Err     error
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

func New(code string, status int, message string) *AppError {
	return &AppError{
		Code:    code,
		Status:  status,
		Message: message,
	}
}

func Validation(message string, details any) *AppError {
	return New("validation_error", http.StatusUnprocessableEntity, message).WithDetails(details)
}

func Unauthorized(message string) *AppError {
	return New("unauthorized", http.StatusUnauthorized, message)
}

func Forbidden(message string) *AppError {
	return New("forbidden", http.StatusForbidden, message)
}

func NotFound(message string) *AppError {
	return New("not_found", http.StatusNotFound, message)
}

func Conflict(message string) *AppError {
	return New("conflict", http.StatusConflict, message)
}

func BadRequest(message string) *AppError {
	return New("bad_request", http.StatusBadRequest, message)
}

func Gone(message string) *AppError {
	return New("gone", http.StatusGone, message)
}

func TooManyRequests(message string) *AppError {
	return New("rate_limited", http.StatusTooManyRequests, message)
}

func Internal(message string) *AppError {
	return New("internal_error", http.StatusInternalServerError, message)
}

func NotImplemented(message string) *AppError {
	return New("not_implemented", http.StatusNotImplemented, message)
}

func FiberErrorHandler(logger *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		var appErr *AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.Status).JSON(dto.ErrorResponse{
				Error: dto.ErrorBody{
					Code:    appErr.Code,
					Message: appErr.Message,
					Details: appErr.Details,
				},
			})
		}

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return c.Status(fiberErr.Code).JSON(dto.ErrorResponse{
				Error: dto.ErrorBody{
					Code:    "fiber_error",
					Message: fiberErr.Message,
					Details: map[string]any{},
				},
			})
		}

		logger.Error("unhandled application error",
			zap.Error(err),
			zap.String("path", c.OriginalURL()),
			zap.String("method", c.Method()),
		)

		return c.Status(http.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error: dto.ErrorBody{
				Code:    "internal_error",
				Message: "internal server error",
				Details: map[string]any{},
			},
		})
	}
}

func HasCode(err error, code string) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}

	return false
}
