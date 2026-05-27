package auth

import (
	"context"
	"strings"

	"course_work/internal/apperrors"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) Refresh(ctx context.Context, input RefreshInput) (*TokenPair, error) {
	if strings.TrimSpace(input.RefreshToken) == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"refresh_token": "токен оновлення є обов'язковим",
		})
	}

	now := nowUTC()
	var tokens *TokenPair

	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		session, err := s.sessions.GetByRefreshTokenHashForUpdate(txCtx, platformauth.HashToken(input.RefreshToken))
		if err != nil {
			if apperrors.HasCode(err, "not_found") {
				return apperrors.Unauthorized("некоректний токен оновлення")
			}

			return err
		}

		if session.RevokedAt != nil || nowUTC().After(session.ExpiresAt) {
			return apperrors.Unauthorized("некоректний токен оновлення")
		}

		user, err := s.users.GetByID(txCtx, session.UserID)
		if err != nil {
			return apperrors.Unauthorized("некоректний токен оновлення")
		}

		if err := ensureUserCanAuthenticate(user); err != nil {
			return err
		}

		if err := s.sessions.RevokeByID(txCtx, session.ID, now); err != nil {
			return err
		}

		issued, err := s.issueSession(
			txCtx,
			*user,
			fallbackString(strings.TrimSpace(input.UserAgent), session.UserAgent),
			fallbackString(strings.TrimSpace(input.IPAddress), session.IPAddress),
			now,
		)
		if err != nil {
			return err
		}

		tokens = issued
		return nil
	})
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func fallbackString(preferred string, fallback string) string {
	if preferred != "" {
		return preferred
	}

	return fallback
}
