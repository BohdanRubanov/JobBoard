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
		return apperrors.Validation("некоректний запит", map[string]string{
			"token": "токен є обов'язковим",
		})
	}

	now := nowUTC()
	var verifiedUserID uuid.UUID
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		verificationToken, err := s.emailVerificationTokens.GetByTokenHashForUpdate(txCtx, platformauth.HashToken(input.Token))
		if err != nil {
			if apperrors.HasCode(err, "not_found") {
				return apperrors.BadRequest("некоректний токен підтвердження")
			}

			return err
		}

		if err := validateTokenState(verificationToken.ExpiresAt, verificationToken.UsedAt, "verification token is expired or already used"); err != nil {
			return err
		}

		if err := s.emailVerificationTokens.MarkUsed(txCtx, verificationToken.ID, now); err != nil {
			return err
		}

		if err := s.users.MarkEmailVerified(txCtx, verificationToken.UserID, now); err != nil {
			return err
		}

		verifiedUserID = verificationToken.UserID

		return nil
	}); err != nil {
		return err
	}

	s.logger.Info("audit email verified",
		zap.String("action", "email_verified"),
		zap.String("result", "success"),
		zap.String("user_id", verifiedUserID.String()),
	)

	return nil
}

func (s *Service) ResendVerification(ctx context.Context, input ResendVerificationInput) (*ResendVerificationResult, error) {
	if input.UserID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	user, err := s.users.GetByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt != nil {
		return &ResendVerificationResult{AlreadyVerified: true}, nil
	}

	rawToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate verification token: %w", err)
	}

	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.emailVerificationTokens.Create(txCtx, &domain.EmailVerificationToken{
			UserID:    user.ID,
			TokenHash: platformauth.HashToken(rawToken),
			ExpiresAt: nowUTC().Add(s.authConfig.EmailVerificationTokenTTL),
		})
	}); err != nil {
		return nil, err
	}

	if s.emailSender != nil {
		if err := s.emailSender.SendEmailVerification(ctx, *user, rawToken); err != nil {
			s.logger.Error("failed to send verification email", zap.Error(err), zap.String("user_id", user.ID.String()))
		}
	}

	return &ResendVerificationResult{}, nil
}
