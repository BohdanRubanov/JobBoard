package auth

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

func (s *Service) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	if err := validateRegisterInput(input); err != nil {
		return nil, err
	}

	now := nowUTC()
	email := normalizeEmail(input.Email)
	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)

	passwordHash, err := s.passwordHasher.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	rawVerificationToken, err := s.tokenManager.GenerateOpaqueToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate email verification token: %w", err)
	}

	verificationTokenHash := platformauth.HashToken(rawVerificationToken)
	var result *AuthResult

	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		user := &domain.User{
			Email:        email,
			PasswordHash: passwordHash,
			Role:         input.Role,
			Status:       domain.UserStatusPendingEmailVerification,
		}

		if err := s.users.Create(txCtx, user); err != nil {
			return err
		}

		switch input.Role {
		case domain.UserRoleCandidate:
			if err := s.candidateProfiles.Create(txCtx, &domain.CandidateProfile{
				UserID:    user.ID,
				FirstName: firstName,
				LastName:  lastName,
			}); err != nil {
				return err
			}
		case domain.UserRoleRecruiter:
			companyName := strings.TrimSpace(*input.CompanyName)
			companySlug, err := s.generateUniqueCompanySlug(txCtx, companyName)
			if err != nil {
				return err
			}

			company := &domain.Company{
				Name:            companyName,
				Slug:            companySlug,
				Status:          domain.CompanyStatusActive,
				CreatedByUserID: user.ID,
			}

			if err := s.companies.Create(txCtx, company); err != nil {
				return err
			}

			if err := s.recruiterProfiles.Create(txCtx, &domain.RecruiterProfile{
				UserID:    user.ID,
				CompanyID: company.ID,
				FirstName: firstName,
				LastName:  lastName,
			}); err != nil {
				return err
			}
		}

		if err := s.emailVerificationTokens.Create(txCtx, &domain.EmailVerificationToken{
			UserID:    user.ID,
			TokenHash: verificationTokenHash,
			ExpiresAt: now.Add(s.authConfig.EmailVerificationTokenTTL),
		}); err != nil {
			return err
		}

		tokens, err := s.issueSession(txCtx, *user, input.UserAgent, input.IPAddress, now)
		if err != nil {
			return err
		}

		result = &AuthResult{
			User:   *user,
			Tokens: *tokens,
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("user registered",
		zap.String("user_id", result.User.ID.String()),
		zap.String("email", result.User.Email),
		zap.String("role", result.User.Role),
	)
	s.logger.Info("audit auth register",
		zap.String("action", "register"),
		zap.String("result", "success"),
		zap.String("user_id", result.User.ID.String()),
		zap.String("session_id", result.Tokens.SessionID.String()),
		zap.String("role", result.User.Role),
		zap.String("ip", input.IPAddress),
		zap.String("user_agent", input.UserAgent),
	)

	if s.emailSender != nil {
		if err := s.emailSender.SendEmailVerification(ctx, result.User, rawVerificationToken); err != nil {
			s.logger.Error("failed to send verification email", zap.Error(err), zap.String("user_id", result.User.ID.String()))
		}
	}

	return result, nil
}
