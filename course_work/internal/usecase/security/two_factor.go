package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) GetTwoFactorStatus(ctx context.Context, userID uuid.UUID) (*TwoFactorStatus, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	if s.twoFactors == nil {
		return &TwoFactorStatus{Enabled: false}, nil
	}
	settings, err := s.twoFactors.GetSettingsByUserID(ctx, userID)
	if err != nil {
		if apperrors.HasCode(err, "not_found") {
			return &TwoFactorStatus{Enabled: false}, nil
		}
		return nil, err
	}
	return &TwoFactorStatus{Enabled: settings.Enabled, EnabledAt: settings.EnabledAt}, nil
}

func (s *Service) SetupTwoFactor(ctx context.Context, userID uuid.UUID) (*TwoFactorSetup, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	if s.twoFactors == nil {
		return nil, apperrors.Internal("two-factor repository is not configured")
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	secret, err := platformauth.GenerateTOTPSecret()
	if err != nil {
		return nil, err
	}
	encrypted, err := platformauth.EncryptSecret(secret, s.secretKeyMaterial())
	if err != nil {
		return nil, fmt.Errorf("encrypt two-factor secret: %w", err)
	}

	settings := &domain.TwoFactorSettings{
		UserID:              userID,
		TOTPSecretEncrypted: encrypted,
		Enabled:             false,
	}
	if err := s.twoFactors.UpsertSettings(ctx, settings); err != nil {
		return nil, err
	}

	issuer := s.issuer()
	return &TwoFactorSetup{
		OTPAUTHURL: platformauth.BuildOTPAuthURL(issuer, user.Email, secret),
		Secret:     secret,
		Issuer:     issuer,
		Account:    user.Email,
	}, nil
}

func (s *Service) EnableTwoFactor(ctx context.Context, userID uuid.UUID, code string) (*TwoFactorStatus, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	settings, secret, err := s.twoFactorSecret(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !platformauth.ValidateTOTPCode(secret, code, time.Now().UTC()) {
		return nil, apperrors.Unauthorized("некоректний код автентифікації")
	}
	now := time.Now().UTC()
	if err := s.twoFactors.EnableSettings(ctx, settings.UserID, now); err != nil {
		return nil, err
	}
	s.logger.Info("two-factor enabled", zap.String("user_id", userID.String()))
	return &TwoFactorStatus{Enabled: true, EnabledAt: &now}, nil
}

func (s *Service) DisableTwoFactor(ctx context.Context, userID uuid.UUID, code string) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}
	settings, secret, err := s.twoFactorSecret(ctx, userID)
	if err != nil {
		return err
	}
	if !settings.Enabled {
		return nil
	}
	if !platformauth.ValidateTOTPCode(secret, code, time.Now().UTC()) {
		return apperrors.Unauthorized("некоректний код автентифікації")
	}
	if err := s.twoFactors.DisableSettings(ctx, userID); err != nil {
		return err
	}
	s.logger.Info("two-factor disabled", zap.String("user_id", userID.String()))
	return nil
}

func (s *Service) twoFactorSecret(ctx context.Context, userID uuid.UUID) (*domain.TwoFactorSettings, string, error) {
	if s.twoFactors == nil {
		return nil, "", apperrors.Internal("two-factor repository is not configured")
	}
	settings, err := s.twoFactors.GetSettingsByUserID(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	secret, err := platformauth.DecryptSecret(settings.TOTPSecretEncrypted, s.secretKeyMaterial())
	if err != nil {
		return nil, "", fmt.Errorf("decrypt two-factor secret: %w", err)
	}
	return settings, secret, nil
}

func (s *Service) issuer() string {
	issuer := strings.TrimSpace(s.authConfig.TwoFactorIssuer)
	if issuer == "" {
		return "JobBoard"
	}
	return issuer
}

func (s *Service) secretKeyMaterial() string {
	return s.authConfig.JWTAccessSecret
}
