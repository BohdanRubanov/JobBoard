package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/config"
	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/platform/tx"
)

type UseCase interface {
	Register(ctx context.Context, input RegisterInput) (*AuthResult, error)
	Login(ctx context.Context, input LoginInput) (*AuthResult, error)
	LoginWithGoogle(ctx context.Context, input GoogleLoginInput) (*AuthResult, error)
	VerifyTwoFactorLogin(ctx context.Context, input VerifyTwoFactorInput) (*AuthResult, error)
	Refresh(ctx context.Context, input RefreshInput) (*TokenPair, error)
	Logout(ctx context.Context, input LogoutInput) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	ForgotPassword(ctx context.Context, input ForgotPasswordInput) error
	ResetPassword(ctx context.Context, input ResetPasswordInput) error
	VerifyEmail(ctx context.Context, input VerifyEmailInput) error
	ResendVerification(ctx context.Context, input ResendVerificationInput) error
}

type Dependencies struct {
	Users                   domain.UserRepository
	Sessions                domain.SessionRepository
	TwoFactors              domain.TwoFactorRepository
	PasswordResetTokens     domain.PasswordResetTokenRepository
	EmailVerificationTokens domain.EmailVerificationTokenRepository
	CandidateProfiles       domain.CandidateProfileRepository
	RecruiterProfiles       domain.RecruiterProfileRepository
	Companies               domain.CompanyRepository
	TxManager               tx.Manager
	PasswordHasher          platformauth.PasswordHasher
	TokenManager            platformauth.TokenManager
	GoogleVerifier          *platformauth.GoogleIDTokenVerifier
	EmailSender             EmailSender
	AuthConfig              config.AuthConfig
	Logger                  *zap.Logger
}

type Service struct {
	users                   domain.UserRepository
	sessions                domain.SessionRepository
	twoFactors              domain.TwoFactorRepository
	passwordResetTokens     domain.PasswordResetTokenRepository
	emailVerificationTokens domain.EmailVerificationTokenRepository
	candidateProfiles       domain.CandidateProfileRepository
	recruiterProfiles       domain.RecruiterProfileRepository
	companies               domain.CompanyRepository
	txManager               tx.Manager
	passwordHasher          platformauth.PasswordHasher
	tokenManager            platformauth.TokenManager
	googleVerifier          *platformauth.GoogleIDTokenVerifier
	emailSender             EmailSender
	authConfig              config.AuthConfig
	logger                  *zap.Logger
}

type RegisterInput struct {
	Email       string
	Password    string
	Role        string
	FirstName   string
	LastName    string
	CompanyName *string
	UserAgent   string
	IPAddress   string
}

type LoginInput struct {
	Email     string
	Password  string
	UserAgent string
	IPAddress string
}

type GoogleLoginInput struct {
	Credential string
	Role       string
	UserAgent  string
	IPAddress  string
}

type VerifyTwoFactorInput struct {
	TempToken string
	Code      string
	UserAgent string
	IPAddress string
}

type RefreshInput struct {
	RefreshToken string
	UserAgent    string
	IPAddress    string
}

type LogoutInput struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
}

type ForgotPasswordInput struct {
	Email string
}

type ResetPasswordInput struct {
	Token       string
	NewPassword string
}

type VerifyEmailInput struct {
	Token string
}

type ResendVerificationInput struct {
	UserID uuid.UUID
}

type AuthResult struct {
	User        domain.User
	Tokens      TokenPair
	Requires2FA bool
	TempToken   string
}

type TokenPair struct {
	AccessToken           string
	AccessTokenExpiresAt  int64
	RefreshToken          string
	RefreshTokenExpiresAt int64
	SessionID             uuid.UUID
}

func NewService(deps Dependencies) *Service {
	return &Service{
		users:                   deps.Users,
		sessions:                deps.Sessions,
		twoFactors:              deps.TwoFactors,
		passwordResetTokens:     deps.PasswordResetTokens,
		emailVerificationTokens: deps.EmailVerificationTokens,
		candidateProfiles:       deps.CandidateProfiles,
		recruiterProfiles:       deps.RecruiterProfiles,
		companies:               deps.Companies,
		txManager:               deps.TxManager,
		passwordHasher:          deps.PasswordHasher,
		tokenManager:            deps.TokenManager,
		googleVerifier:          deps.GoogleVerifier,
		emailSender:             deps.EmailSender,
		authConfig:              deps.AuthConfig,
		logger:                  deps.Logger,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
