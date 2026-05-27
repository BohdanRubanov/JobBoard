package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"course_work/internal/config"
)

type TokenManager interface {
	GenerateAccessToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, time.Time, error)
	ParseAccessToken(token string) (*Claims, error)
	GenerateOpaqueToken(length int) (string, error)
}

type Claims struct {
	UserID    uuid.UUID `json:"sub"`
	SessionID uuid.UUID `json:"sid"`
	Role      string    `json:"role"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	issuer    string
	audience  string
	secret    []byte
	tokenTTL  time.Duration
	algorithm jwt.SigningMethod
}

func NewJWTManager(cfg config.AuthConfig) *JWTManager {
	return &JWTManager{
		issuer:    cfg.JWTIssuer,
		audience:  cfg.JWTAudience,
		secret:    []byte(cfg.JWTAccessSecret),
		tokenTTL:  cfg.AccessTokenTTL,
		algorithm: jwt.SigningMethodHS256,
	}
}

func (m *JWTManager) GenerateAccessToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, time.Time, error) {
	expiresAt := time.Now().Add(m.tokenTTL)
	claims := Claims{
		UserID:    userID,
		SessionID: sessionID,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(m.algorithm, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}

	return signed, expiresAt, nil
}

func (m *JWTManager) ParseAccessToken(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(parsedToken *jwt.Token) (any, error) {
		if parsedToken.Method.Alg() != m.algorithm.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", parsedToken.Method.Alg())
		}

		return m.secret, nil
	}, jwt.WithAudience(m.audience), jwt.WithIssuer(m.issuer))
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, fmt.Errorf("invalid access token claims")
	}

	return claims, nil
}

func (m *JWTManager) GenerateOpaqueToken(length int) (string, error) {
	if length <= 0 {
		length = 32
	}

	buffer := make([]byte, length)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate opaque token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}
