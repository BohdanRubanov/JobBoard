package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	UserRoleCandidate = "candidate"
	UserRoleRecruiter = "recruiter"

	UserStatusActive                   = "active"
	UserStatusPendingEmailVerification = "pending_email_verification"
	UserStatusSuspended                = "suspended"
)

type User struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    string
	Role            string
	Status          string
	GoogleSubjectID *string
	AvatarFileID    *uuid.UUID
	AvatarURL       string
	AvatarFile      *File
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	RefreshTokenHash string
	UserAgent        string
	IPAddress        string
	ExpiresAt        time.Time
	LastUsedAt       *time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
}

type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

type EmailVerificationToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

type TwoFactorSettings struct {
	UserID              uuid.UUID
	TOTPSecretEncrypted string
	Enabled             bool
	CreatedAt           time.Time
	UpdatedAt           time.Time
	EnabledAt           *time.Time
}

type TwoFactorLoginToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByGoogleSubjectID(ctx context.Context, googleSubjectID string) (*User, error)
	GetByID(ctx context.Context, userID uuid.UUID) (*User, error)
	UpdateLastLogin(ctx context.Context, userID uuid.UUID, lastLoginAt time.Time) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
	UpdateGoogleSubjectID(ctx context.Context, userID uuid.UUID, googleSubjectID string) error
	SetAvatar(ctx context.Context, userID uuid.UUID, fileID *uuid.UUID, avatarURL string) error
	MarkEmailVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	GetByID(ctx context.Context, sessionID uuid.UUID) (*Session, error)
	GetByRefreshTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	GetByRefreshTokenHashForUpdate(ctx context.Context, tokenHash string) (*Session, error)
	ListActiveByUserID(ctx context.Context, userID uuid.UUID) ([]Session, error)
	RevokeByID(ctx context.Context, sessionID uuid.UUID, revokedAt time.Time) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
	RevokeAllExceptByUserID(ctx context.Context, userID uuid.UUID, exceptSessionID uuid.UUID, revokedAt time.Time) error
}

type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *PasswordResetToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*PasswordResetToken, error)
	MarkUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error
}

type EmailVerificationTokenRepository interface {
	Create(ctx context.Context, token *EmailVerificationToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*EmailVerificationToken, error)
	MarkUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error
}

type TwoFactorRepository interface {
	GetSettingsByUserID(ctx context.Context, userID uuid.UUID) (*TwoFactorSettings, error)
	UpsertSettings(ctx context.Context, settings *TwoFactorSettings) error
	EnableSettings(ctx context.Context, userID uuid.UUID, enabledAt time.Time) error
	DisableSettings(ctx context.Context, userID uuid.UUID) error
	CreateLoginToken(ctx context.Context, token *TwoFactorLoginToken) error
	GetLoginTokenByHashForUpdate(ctx context.Context, tokenHash string) (*TwoFactorLoginToken, error)
	MarkLoginTokenUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error
}
