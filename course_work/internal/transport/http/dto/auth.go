package dto

import "time"

type RegisterRequest struct {
	Email       string  `json:"email" validate:"required,email,max=255"`
	Password    string  `json:"password" validate:"required,min=8,max=72"`
	Role        string  `json:"role" validate:"required,oneof=candidate recruiter"`
	FirstName   string  `json:"first_name" validate:"required,max=100"`
	LastName    string  `json:"last_name" validate:"required,max=100"`
	CompanyName *string `json:"company_name,omitempty" validate:"omitempty,max=255"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type GoogleAuthRequest struct {
	Credential string `json:"credential" validate:"required"`
	Role       string `json:"role" validate:"omitempty,oneof=candidate recruiter"`
}

type VerifyTwoFactorLoginRequest struct {
	TempToken string `json:"temp_token" validate:"required"`
	Code      string `json:"code" validate:"required,len=6,numeric"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

type AuthTokensResponse struct {
	AccessToken           string `json:"access_token"`
	AccessTokenExpiresAt  int64  `json:"access_token_expires_at"`
	RefreshToken          string `json:"refresh_token"`
	RefreshTokenExpiresAt int64  `json:"refresh_token_expires_at"`
	SessionID             string `json:"session_id"`
}

type AuthResponse struct {
	User   UserResponse       `json:"user"`
	Tokens AuthTokensResponse `json:"tokens"`
}

type LoginResponse struct {
	User        UserResponse        `json:"user"`
	Tokens      *AuthTokensResponse `json:"tokens,omitempty"`
	Requires2FA bool                `json:"requires_2fa,omitempty"`
	TempToken   string              `json:"temp_token,omitempty"`
}

type RefreshResponse struct {
	Tokens AuthTokensResponse `json:"tokens"`
}

type UserResponse struct {
	ID              string        `json:"id"`
	Email           string        `json:"email"`
	Role            string        `json:"role"`
	Status          string        `json:"status"`
	AvatarFileID    *string       `json:"avatar_file_id,omitempty"`
	AvatarURL       string        `json:"avatar_url,omitempty"`
	AvatarFile      *FileResponse `json:"avatar_file,omitempty"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at,omitempty"`
}
