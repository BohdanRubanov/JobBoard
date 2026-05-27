package security

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/config"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/platform/tx"
	notificationusecase "course_work/internal/usecase/notification"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type UseCase interface {
	ListSessions(ctx context.Context, userID uuid.UUID, currentSessionID uuid.UUID) ([]SessionInfo, error)
	RevokeSession(ctx context.Context, userID uuid.UUID, targetSessionID uuid.UUID) error
	RevokeOtherSessions(ctx context.Context, userID uuid.UUID, currentSessionID uuid.UUID) error
	ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword string, newPassword string) error
	GetTwoFactorStatus(ctx context.Context, userID uuid.UUID) (*TwoFactorStatus, error)
	SetupTwoFactor(ctx context.Context, userID uuid.UUID) (*TwoFactorSetup, error)
	EnableTwoFactor(ctx context.Context, userID uuid.UUID, code string) (*TwoFactorStatus, error)
	DisableTwoFactor(ctx context.Context, userID uuid.UUID, code string) error
}

type SessionInfo struct {
	ID         uuid.UUID
	UserAgent  string
	IPAddress  string
	ExpiresAt  time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
	IsCurrent  bool
}

type TwoFactorStatus struct {
	Enabled   bool
	EnabledAt *time.Time
}

type TwoFactorSetup struct {
	OTPAUTHURL string
	Secret     string
	Issuer     string
	Account    string
}

type Service struct {
	users          domain.UserRepository
	sessions       domain.SessionRepository
	twoFactors     domain.TwoFactorRepository
	txManager      tx.Manager
	passwordHasher PasswordHasher
	authConfig     config.AuthConfig
	notifications  notificationusecase.Creator
	logger         *zap.Logger
}

func NewService(
	users domain.UserRepository,
	sessions domain.SessionRepository,
	twoFactors domain.TwoFactorRepository,
	txManager tx.Manager,
	passwordHasher PasswordHasher,
	authConfig config.AuthConfig,
	notifications notificationusecase.Creator,
	logger *zap.Logger,
) *Service {
	return &Service{
		users:          users,
		sessions:       sessions,
		twoFactors:     twoFactors,
		txManager:      txManager,
		passwordHasher: passwordHasher,
		authConfig:     authConfig,
		notifications:  notifications,
		logger:         logger,
	}
}

func (s *Service) ListSessions(ctx context.Context, userID uuid.UUID, currentSessionID uuid.UUID) ([]SessionInfo, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("authentication required")
	}

	sessions, err := s.sessions.ListActiveByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]SessionInfo, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, SessionInfo{
			ID:         session.ID,
			UserAgent:  session.UserAgent,
			IPAddress:  session.IPAddress,
			ExpiresAt:  session.ExpiresAt,
			LastUsedAt: session.LastUsedAt,
			CreatedAt:  session.CreatedAt,
			IsCurrent:  session.ID == currentSessionID,
		})
	}

	return result, nil
}

func (s *Service) RevokeSession(ctx context.Context, userID uuid.UUID, targetSessionID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	session, err := s.sessions.GetByID(ctx, targetSessionID)
	if err != nil {
		return err
	}

	if session.UserID != userID {
		return apperrors.Forbidden("cannot revoke session you do not own")
	}

	if err := s.sessions.RevokeByID(ctx, targetSessionID, time.Now().UTC()); err != nil {
		return err
	}

	s.logger.Info("session revoked",
		zap.String("user_id", userID.String()),
		zap.String("session_id", targetSessionID.String()),
	)
	s.logger.Info("audit session revoked",
		zap.String("action", "session_revoked"),
		zap.String("result", "success"),
		zap.String("user_id", userID.String()),
		zap.String("session_id", targetSessionID.String()),
	)

	return nil
}

func (s *Service) RevokeOtherSessions(ctx context.Context, userID uuid.UUID, currentSessionID uuid.UUID) error {
	if userID == uuid.Nil || currentSessionID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.sessions.RevokeAllExceptByUserID(txCtx, userID, currentSessionID, time.Now().UTC())
	}); err != nil {
		return err
	}

	s.logger.Info("other sessions revoked",
		zap.String("user_id", userID.String()),
		zap.String("current_session_id", currentSessionID.String()),
	)
	s.logger.Info("audit session revoked",
		zap.String("action", "sessions_revoked_except_current"),
		zap.String("result", "success"),
		zap.String("user_id", userID.String()),
		zap.String("session_id", currentSessionID.String()),
	)
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword string, newPassword string) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	if strings.TrimSpace(currentPassword) == "" || strings.TrimSpace(newPassword) == "" {
		return apperrors.Validation("invalid request", map[string]string{
			"current_password": "current password is required",
			"new_password":     "new password is required",
		})
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := s.passwordHasher.Compare(user.PasswordHash, currentPassword); err != nil {
		return apperrors.Unauthorized("current password is invalid")
	}

	if err := s.passwordHasher.Compare(user.PasswordHash, newPassword); err == nil {
		return apperrors.Validation("invalid request", map[string]string{
			"new_password": "new password must differ from current password",
		})
	}

	newHash, err := s.passwordHasher.Hash(newPassword)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdatePassword(txCtx, userID, newHash); err != nil {
			return err
		}

		if err := s.sessions.RevokeAllByUserID(txCtx, userID, now); err != nil {
			return err
		}

		if s.notifications != nil {
			if _, err := s.notifications.Create(txCtx, notificationusecase.CreateInput{
				UserID: userID,
				Type:   domain.NotificationTypeSecurityAlert,
				Title:  "Password changed",
				Body:   "Your account password was changed and active sessions were revoked.",
				Payload: map[string]any{
					"event": "password_changed",
				},
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return err
	}

	s.logger.Info("password changed", zap.String("user_id", userID.String()))
	s.logger.Info("audit password changed",
		zap.String("action", "password_changed"),
		zap.String("result", "success"),
		zap.String("user_id", userID.String()),
	)
	return nil
}

var _ PasswordHasher = (*platformauth.Argon2Hasher)(nil)
