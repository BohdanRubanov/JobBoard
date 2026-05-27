package auth

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

func (s *Service) LoginWithGoogle(ctx context.Context, input GoogleLoginInput) (*AuthResult, error) {
	if strings.TrimSpace(s.authConfig.GoogleClientID) == "" {
		return nil, apperrors.New("external_auth_not_configured", 503, "Google OAuth is not configured")
	}
	if s.googleVerifier == nil {
		return nil, apperrors.Internal("google verifier is not configured")
	}

	payload, err := s.googleVerifier.Verify(ctx, strings.TrimSpace(input.Credential), s.authConfig.GoogleClientID)
	if err != nil {
		s.logger.Warn("google token verification failed", zap.Error(err), zap.String("ip", input.IPAddress))
		return nil, apperrors.Unauthorized("invalid Google credential")
	}

	role := strings.TrimSpace(input.Role)
	if role == "" {
		role = domain.UserRoleCandidate
	}
	if role != domain.UserRoleCandidate && role != domain.UserRoleRecruiter {
		return nil, apperrors.Validation("invalid request", map[string]string{"role": "role must be candidate or recruiter"})
	}

	email := normalizeEmail(payload.Email)
	firstName := strings.TrimSpace(payload.GivenName)
	lastName := strings.TrimSpace(payload.FamilyName)
	if firstName == "" {
		firstName = emailLocalPart(email)
	}
	if lastName == "" {
		lastName = "User"
	}

	now := nowUTC()
	var result *AuthResult
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		user, err := s.users.GetByEmail(txCtx, email)
		if err != nil {
			if !apperrors.HasCode(err, "not_found") {
				return err
			}

			passwordToken, err := s.tokenManager.GenerateOpaqueToken(32)
			if err != nil {
				return err
			}
			passwordHash, err := s.passwordHasher.Hash(passwordToken)
			if err != nil {
				return err
			}
			verifiedAt := now
			googleSubjectID := payload.Subject
			user = &domain.User{
				Email:           email,
				PasswordHash:    passwordHash,
				Role:            role,
				Status:          domain.UserStatusActive,
				GoogleSubjectID: &googleSubjectID,
				AvatarURL:       strings.TrimSpace(payload.Picture),
				EmailVerifiedAt: &verifiedAt,
			}
			if err := s.users.Create(txCtx, user); err != nil {
				return err
			}
			if role == domain.UserRoleCandidate {
				if err := s.candidateProfiles.Create(txCtx, &domain.CandidateProfile{
					UserID:    user.ID,
					FirstName: firstName,
					LastName:  lastName,
				}); err != nil {
					return err
				}
			} else {
				return apperrors.Validation("invalid request", map[string]string{"role": "Google recruiter signup requires company registration"})
			}
		}

		if err := ensureUserCanAuthenticate(user); err != nil {
			return err
		}
		if user.GoogleSubjectID != nil && *user.GoogleSubjectID != "" && *user.GoogleSubjectID != payload.Subject {
			return apperrors.Conflict("email is already linked to another Google account")
		}
		if user.GoogleSubjectID == nil || *user.GoogleSubjectID == "" {
			if err := s.users.UpdateGoogleSubjectID(txCtx, user.ID, payload.Subject); err != nil {
				return err
			}
			user.GoogleSubjectID = &payload.Subject
		}
		if user.AvatarURL == "" && payload.Picture != "" && user.AvatarFileID == nil {
			if err := s.users.SetAvatar(txCtx, user.ID, nil, strings.TrimSpace(payload.Picture)); err != nil {
				return err
			}
			user.AvatarURL = strings.TrimSpace(payload.Picture)
		}
		if user.EmailVerifiedAt == nil {
			if err := s.users.MarkEmailVerified(txCtx, user.ID, now); err != nil {
				return err
			}
			user.EmailVerifiedAt = &now
			user.Status = domain.UserStatusActive
		}
		if err := s.users.UpdateLastLogin(txCtx, user.ID, now); err != nil {
			return err
		}
		tokens, err := s.issueSession(txCtx, *user, input.UserAgent, input.IPAddress, now)
		if err != nil {
			return err
		}
		user.LastLoginAt = &now
		result = &AuthResult{User: *user, Tokens: *tokens}
		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("user logged in with google",
		zap.String("user_id", result.User.ID.String()),
		zap.String("email", result.User.Email),
		zap.String("session_id", result.Tokens.SessionID.String()),
	)
	return result, nil
}

func emailLocalPart(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		return "Google"
	}
	return strings.TrimSpace(parts[0])
}
