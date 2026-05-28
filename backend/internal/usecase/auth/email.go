package auth

import (
	"context"

	"backend/internal/domain"
)

type EmailSender interface {
	SendEmailVerification(ctx context.Context, user domain.User, rawToken string) error
}
