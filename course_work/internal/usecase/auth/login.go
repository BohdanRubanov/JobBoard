package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) Login(ctx context.Context, input LoginInput) (*AuthResult, error) {
	email := normalizeEmail(input.Email)
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			s.logger.Warn("audit auth login",
				zap.String("action", "login"),
				zap.String("result", "failure"),
				zap.String("reason", "invalid_credentials"),
				zap.String("ip", input.IPAddress),
				zap.String("user_agent", input.UserAgent),
			)
			return nil, apperrors.Unauthorized("невірні облікові дані")
		}

		return nil, err
	}

	if err := ensureUserCanAuthenticate(user); err != nil {
		return nil, err
	}

	if err := s.passwordHasher.Compare(user.PasswordHash, input.Password); err != nil {
		s.logger.Warn("audit auth login",
			zap.String("action", "login"),
			zap.String("result", "failure"),
			zap.String("reason", "invalid_credentials"),
			zap.String("user_id", user.ID.String()),
			zap.String("ip", input.IPAddress),
			zap.String("user_agent", input.UserAgent),
		)
		return nil, apperrors.Unauthorized("невірні облікові дані")
	}

	if enabled, err := s.isTwoFactorEnabled(ctx, user.ID); err != nil {
		return nil, err
	} else if enabled {
		tempToken, err := s.createTwoFactorLoginToken(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		return &AuthResult{
			User:        *user,
			Requires2FA: true,
			TempToken:   tempToken,
		}, nil
	}

	now := nowUTC()
	var tokens *TokenPair
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdateLastLogin(txCtx, user.ID, now); err != nil {
			return err
		}

		issued, err := s.issueSession(txCtx, *user, input.UserAgent, input.IPAddress, now)
		if err != nil {
			return err
		}

		tokens = issued
		return nil
	}); err != nil {
		return nil, err
	}

	user.LastLoginAt = &now

	s.logger.Info("user logged in",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)
	s.logger.Info("audit auth login",
		zap.String("action", "login"),
		zap.String("result", "success"),
		zap.String("user_id", user.ID.String()),
		zap.String("session_id", tokens.SessionID.String()),
		zap.String("ip", input.IPAddress),
		zap.String("user_agent", input.UserAgent),
	)

	return &AuthResult{
		User:   *user,
		Tokens: *tokens,
	}, nil
}

func (s *Service) VerifyTwoFactorLogin(ctx context.Context, input VerifyTwoFactorInput) (*AuthResult, error) {
	if s.twoFactors == nil {
		return nil, apperrors.Unauthorized("two-factor authentication is not available")
	}
	if input.TempToken == "" || input.Code == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"temp_token": "тимчасовий токен є обов'язковим",
			"code":       "код автентифікації є обов'язковим",
		})
	}

	now := nowUTC()
	var result *AuthResult
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		token, err := s.twoFactors.GetLoginTokenByHashForUpdate(txCtx, platformauth.HashToken(input.TempToken))
		if err != nil {
			return apperrors.Unauthorized("некоректний або прострочений токен 2FA")
		}
		if token.UsedAt != nil || now.After(token.ExpiresAt) {
			return apperrors.Unauthorized("некоректний або прострочений токен 2FA")
		}

		user, err := s.users.GetByID(txCtx, token.UserID)
		if err != nil {
			return err
		}
		if err := ensureUserCanAuthenticate(user); err != nil {
			return err
		}

		settings, err := s.twoFactors.GetSettingsByUserID(txCtx, user.ID)
		if err != nil || !settings.Enabled {
			return apperrors.Unauthorized("two-factor authentication is not enabled")
		}
		secret, err := platformauth.DecryptSecret(settings.TOTPSecretEncrypted, s.authConfig.JWTAccessSecret)
		if err != nil {
			return fmt.Errorf("decrypt two-factor secret: %w", err)
		}
		if !platformauth.ValidateTOTPCode(secret, input.Code, now) {
			return apperrors.Unauthorized("некоректний код автентифікації")
		}

		if err := s.twoFactors.MarkLoginTokenUsed(txCtx, token.ID, now); err != nil {
			return err
		}
		if err := s.users.UpdateLastLogin(txCtx, user.ID, now); err != nil {
			return err
		}
		issued, err := s.issueSession(txCtx, *user, input.UserAgent, input.IPAddress, now)
		if err != nil {
			return err
		}
		user.LastLoginAt = &now
		result = &AuthResult{User: *user, Tokens: *issued}
		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("user completed two-factor login",
		zap.String("user_id", result.User.ID.String()),
		zap.String("session_id", result.Tokens.SessionID.String()),
	)
	return result, nil
}

func (s *Service) isTwoFactorEnabled(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.twoFactors == nil {
		return false, nil
	}
	settings, err := s.twoFactors.GetSettingsByUserID(ctx, userID)
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			return false, nil
		}
		return false, err
	}
	return settings.Enabled, nil
}

func (s *Service) createTwoFactorLoginToken(ctx context.Context, userID uuid.UUID) (string, error) {
	rawToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return "", fmt.Errorf("generate two-factor login token: %w", err)
	}
	token := &domain.TwoFactorLoginToken{
		UserID:    userID,
		TokenHash: platformauth.HashToken(rawToken),
		ExpiresAt: nowUTC().Add(s.authConfig.TwoFactorTempTokenTTL),
	}
	if err := s.twoFactors.CreateLoginToken(ctx, token); err != nil {
		return "", err
	}
	return rawToken, nil
}

func (s *Service) Logout(ctx context.Context, input LogoutInput) error {
	if input.UserID == uuid.Nil || input.SessionID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if err := s.sessions.RevokeByID(ctx, input.SessionID, nowUTC()); err != nil {
		return err
	}

	s.logger.Info("session logged out",
		zap.String("user_id", input.UserID.String()),
		zap.String("session_id", input.SessionID.String()),
	)
	s.logger.Info("audit auth logout",
		zap.String("action", "logout"),
		zap.String("result", "success"),
		zap.String("user_id", input.UserID.String()),
		zap.String("session_id", input.SessionID.String()),
	)

	return nil
}

func (s *Service) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.sessions.RevokeAllByUserID(txCtx, userID, nowUTC())
	}); err != nil {
		return err
	}

	s.logger.Info("all sessions logged out", zap.String("user_id", userID.String()))
	s.logger.Info("audit auth logout all",
		zap.String("action", "logout_all"),
		zap.String("result", "success"),
		zap.String("user_id", userID.String()),
	)
	return nil
}
