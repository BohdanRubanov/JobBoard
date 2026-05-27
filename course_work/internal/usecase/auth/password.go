package auth

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) ForgotPassword(ctx context.Context, input ForgotPasswordInput) error {
	email := normalizeEmail(input.Email)
	if email == "" {
		return apperrors.Validation("invalid request", map[string]string{
			"email": "email is required",
		})
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			s.logger.Info("audit password reset requested",
				zap.String("action", "password_reset_requested"),
				zap.String("result", "accepted"),
				zap.String("reason", "email_not_found_hidden"),
			)
			return nil
		}

		return err
	}

	rawToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return fmt.Errorf("generate password reset token: %w", err)
	}

	if err := s.passwordResetTokens.Create(ctx, &domain.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: platformauth.HashToken(rawToken),
		ExpiresAt: nowUTC().Add(s.authConfig.PasswordResetTokenTTL),
	}); err != nil {
		return err
	}

	if s.emailSender != nil {
		if err := s.emailSender.SendPasswordReset(ctx, *user, rawToken); err != nil {
			s.logger.Error("failed to send password reset email", zap.Error(err), zap.String("user_id", user.ID.String()))
		}
	}

	s.logger.Info("audit password reset requested",
		zap.String("action", "password_reset_requested"),
		zap.String("result", "accepted"),
		zap.String("user_id", user.ID.String()),
	)

	return nil
}

func (s *Service) ResetPassword(ctx context.Context, input ResetPasswordInput) error {
	if strings.TrimSpace(input.Token) == "" {
		return apperrors.Validation("invalid request", map[string]string{
			"token": "token is required",
		})
	}

	resetToken, err := s.passwordResetTokens.GetByTokenHash(ctx, platformauth.HashToken(input.Token))
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			return apperrors.BadRequest("invalid reset token")
		}

		return err
	}

	if err := validateTokenState(resetToken.ExpiresAt, resetToken.UsedAt, "password reset token is expired or already used"); err != nil {
		return err
	}

	passwordHash, err := s.passwordHasher.Hash(input.NewPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	now := nowUTC()
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdatePassword(txCtx, resetToken.UserID, passwordHash); err != nil {
			return err
		}

		if err := s.passwordResetTokens.MarkUsed(txCtx, resetToken.ID, now); err != nil {
			return err
		}

		if err := s.sessions.RevokeAllByUserID(txCtx, resetToken.UserID, now); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	s.logger.Info("audit password reset completed",
		zap.String("action", "password_reset_completed"),
		zap.String("result", "success"),
		zap.String("user_id", resetToken.UserID.String()),
	)

	return nil
}
