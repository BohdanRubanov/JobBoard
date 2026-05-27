package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) VerifyEmail(ctx context.Context, input VerifyEmailInput) error {
	if strings.TrimSpace(input.Token) == "" {
		return apperrors.Validation("invalid request", map[string]string{
			"token": "token is required",
		})
	}

	verificationToken, err := s.emailVerificationTokens.GetByTokenHash(ctx, platformauth.HashToken(input.Token))
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			return apperrors.BadRequest("invalid verification token")
		}

		return err
	}

	if err := validateTokenState(verificationToken.ExpiresAt, verificationToken.UsedAt, "verification token is expired or already used"); err != nil {
		return err
	}

	now := nowUTC()
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.MarkEmailVerified(txCtx, verificationToken.UserID, now); err != nil {
			return err
		}

		if err := s.emailVerificationTokens.MarkUsed(txCtx, verificationToken.ID, now); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	s.logger.Info("audit email verified",
		zap.String("action", "email_verified"),
		zap.String("result", "success"),
		zap.String("user_id", verificationToken.UserID.String()),
	)

	return nil
}

func (s *Service) ResendVerification(ctx context.Context, input ResendVerificationInput) error {
	if input.UserID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	user, err := s.users.GetByID(ctx, input.UserID)
	if err != nil {
		return err
	}

	if user.EmailVerifiedAt != nil {
		return apperrors.Conflict("email is already verified")
	}

	rawToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return fmt.Errorf("generate verification token: %w", err)
	}

	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.emailVerificationTokens.Create(txCtx, &domain.EmailVerificationToken{
			UserID:    user.ID,
			TokenHash: platformauth.HashToken(rawToken),
			ExpiresAt: nowUTC().Add(s.authConfig.EmailVerificationTokenTTL),
		})
	}); err != nil {
		return err
	}

	if s.emailSender != nil {
		if err := s.emailSender.SendEmailVerification(ctx, *user, rawToken); err != nil {
			s.logger.Error("failed to send verification email", zap.Error(err), zap.String("user_id", user.ID.String()))
		}
	}

	return nil
}
