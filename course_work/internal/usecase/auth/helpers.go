package auth

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
	"course_work/pkg/slug"
)

func nowUTC() time.Time {
	return time.Now().UTC()
}

func (s *Service) issueSession(ctx context.Context, user domain.User, userAgent string, ipAddress string, now time.Time) (*TokenPair, error) {
	rawRefreshToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	refreshTokenHash := platformauth.HashToken(rawRefreshToken)
	session := &domain.Session{
		UserID:           user.ID,
		RefreshTokenHash: refreshTokenHash,
		UserAgent:        strings.TrimSpace(userAgent),
		IPAddress:        strings.TrimSpace(ipAddress),
		ExpiresAt:        now.Add(s.authConfig.RefreshTokenTTL),
	}

	if err := s.sessions.Create(ctx, session); err != nil {
		return nil, err
	}

	accessToken, accessExpiresAt, err := s.tokenManager.GenerateAccessToken(user.ID, user.Role, session.ID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &TokenPair{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt.Unix(),
		RefreshToken:          rawRefreshToken,
		RefreshTokenExpiresAt: session.ExpiresAt.Unix(),
		SessionID:             session.ID,
	}, nil
}

func validateRegisterInput(input RegisterInput) error {
	input.Email = normalizeEmail(input.Email)

	if input.Email == "" || input.Password == "" {
		return apperrors.Validation("некоректний запит", map[string]string{
			"email":    "email є обов'язковим",
			"password": "пароль є обов'язковим",
		})
	}

	var hasLetter, hasDigit bool
	for _, r := range input.Password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter {
		return apperrors.Validation("некоректний запит", map[string]string{
			"password": "Пароль має містити хоча б одну літеру.",
		})
	}
	if !hasDigit {
		return apperrors.Validation("некоректний запит", map[string]string{
			"password": "Пароль має містити хоча б одну цифру.",
		})
	}

	if strings.TrimSpace(input.FirstName) == "" || strings.TrimSpace(input.LastName) == "" {
		return apperrors.Validation("некоректний запит", map[string]string{
			"first_name": "ім'я є обов'язковим",
			"last_name":  "прізвище є обов'язковим",
		})
	}

	switch input.Role {
	case domain.UserRoleCandidate:
	case domain.UserRoleRecruiter:
		if input.CompanyName == nil || strings.TrimSpace(*input.CompanyName) == "" {
			return apperrors.Validation("некоректний запит", map[string]string{
				"company_name": "назва компанії є обов'язковою для реєстрації рекрутера",
			})
		}
	default:
		return apperrors.Validation("некоректний запит", map[string]string{
			"role": "роль має бути candidate або recruiter",
		})
	}

	return nil
}

func ensureUserCanAuthenticate(user *domain.User) error {
	if user.Status == domain.UserStatusSuspended {
		return apperrors.Forbidden("акаунт користувача призупинено")
	}

	return nil
}

func validateTokenState(expiresAt time.Time, usedAt *time.Time, invalidMessage string) error {
	if usedAt != nil {
		return apperrors.Gone(invalidMessage)
	}

	if nowUTC().After(expiresAt) {
		return apperrors.Gone(invalidMessage)
	}

	return nil
}

func (s *Service) generateUniqueCompanySlug(ctx context.Context, name string) (string, error) {
	base := slug.Make(name)
	if base == "" {
		base = "company"
	}

	candidate := base
	for attempt := 0; attempt < 5; attempt++ {
		exists, err := s.companies.ExistsBySlug(ctx, candidate)
		if err != nil {
			return "", fmt.Errorf("check company slug: %w", err)
		}

		if !exists {
			return candidate, nil
		}

		candidate = fmt.Sprintf("%s-%s", base, uuid.NewString()[:8])
	}

	return "", apperrors.Conflict("не вдалося згенерувати унікальний slug компанії")
}
