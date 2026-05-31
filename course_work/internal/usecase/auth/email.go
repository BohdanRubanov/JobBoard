package auth

import (
	"context"

	"course_work/internal/domain"
)

type EmailSender interface {
	SendEmailVerification(ctx context.Context, user domain.User, rawToken string) error
}
