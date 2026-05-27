package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

type SessionRepository struct {
	pool *pgxpool.Pool
}

type PasswordResetTokenRepository struct {
	pool *pgxpool.Pool
}

type EmailVerificationTokenRepository struct {
	pool *pgxpool.Pool
}

type TwoFactorRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

func NewPasswordResetTokenRepository(pool *pgxpool.Pool) *PasswordResetTokenRepository {
	return &PasswordResetTokenRepository{pool: pool}
}

func NewEmailVerificationTokenRepository(pool *pgxpool.Pool) *EmailVerificationTokenRepository {
	return &EmailVerificationTokenRepository{pool: pool}
}

func NewTwoFactorRepository(pool *pgxpool.Pool) *TwoFactorRepository {
	return &TwoFactorRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
INSERT INTO users (
	email,
	password_hash,
	role,
	status,
	google_subject_id,
	avatar_file_id,
	avatar_url,
	email_verified_at,
	last_login_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.Status,
		user.GoogleSubjectID,
		user.AvatarFileID,
		nullIfEmpty(user.AvatarURL),
		user.EmailVerifiedAt,
		user.LastLoginAt,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "users_email_key") {
			return apperrors.Conflict("email is already taken")
		}
		if isUniqueViolation(err, "users_google_subject_id_key") {
			return apperrors.Conflict("google account is already linked")
		}

		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
SELECT
	u.id,
	u.email,
	u.password_hash,
	u.role,
	u.status,
	u.google_subject_id,
	u.avatar_file_id,
	COALESCE(u.avatar_url, ''),
	af.id,
	af.owner_user_id,
	COALESCE(af.original_name, ''),
	COALESCE(af.stored_name, ''),
	COALESCE(af.storage_path, ''),
	COALESCE(af.mime_type, ''),
	af.size_bytes,
	COALESCE(af.purpose, ''),
	af.created_at,
	u.email_verified_at,
	u.last_login_at,
	u.created_at,
	u.updated_at
FROM users u
LEFT JOIN files af ON af.id = u.avatar_file_id
WHERE u.email = $1;
`

	return scanUser(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, email))
}

func (r *UserRepository) GetByGoogleSubjectID(ctx context.Context, googleSubjectID string) (*domain.User, error) {
	const query = `
SELECT
	u.id,
	u.email,
	u.password_hash,
	u.role,
	u.status,
	u.google_subject_id,
	u.avatar_file_id,
	COALESCE(u.avatar_url, ''),
	af.id,
	af.owner_user_id,
	COALESCE(af.original_name, ''),
	COALESCE(af.stored_name, ''),
	COALESCE(af.storage_path, ''),
	COALESCE(af.mime_type, ''),
	af.size_bytes,
	COALESCE(af.purpose, ''),
	af.created_at,
	u.email_verified_at,
	u.last_login_at,
	u.created_at,
	u.updated_at
FROM users u
LEFT JOIN files af ON af.id = u.avatar_file_id
WHERE u.google_subject_id = $1;
`

	return scanUser(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, googleSubjectID))
}

func (r *UserRepository) GetByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	const query = `
SELECT
	u.id,
	u.email,
	u.password_hash,
	u.role,
	u.status,
	u.google_subject_id,
	u.avatar_file_id,
	COALESCE(u.avatar_url, ''),
	af.id,
	af.owner_user_id,
	COALESCE(af.original_name, ''),
	COALESCE(af.stored_name, ''),
	COALESCE(af.storage_path, ''),
	COALESCE(af.mime_type, ''),
	af.size_bytes,
	COALESCE(af.purpose, ''),
	af.created_at,
	u.email_verified_at,
	u.last_login_at,
	u.created_at,
	u.updated_at
FROM users u
LEFT JOIN files af ON af.id = u.avatar_file_id
WHERE u.id = $1;
`

	return scanUser(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID))
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID, lastLoginAt time.Time) error {
	const query = `
UPDATE users
SET last_login_at = $2, updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, lastLoginAt)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}

	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	const query = `
UPDATE users
SET password_hash = $2, updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}

	return nil
}

func (r *UserRepository) UpdateGoogleSubjectID(ctx context.Context, userID uuid.UUID, googleSubjectID string) error {
	const query = `
UPDATE users
SET google_subject_id = $2, updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, googleSubjectID)
	if err != nil {
		if isUniqueViolation(err, "users_google_subject_id_key") {
			return apperrors.Conflict("google account is already linked")
		}
		return fmt.Errorf("update google subject id: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func (r *UserRepository) SetAvatar(ctx context.Context, userID uuid.UUID, fileID *uuid.UUID, avatarURL string) error {
	const query = `
UPDATE users
SET avatar_file_id = $2,
    avatar_url = $3,
    updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, fileID, nullIfEmpty(avatarURL))
	if err != nil {
		return fmt.Errorf("set user avatar: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func (r *UserRepository) MarkEmailVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	const query = `
UPDATE users
SET email_verified_at = $2,
    status = CASE WHEN status = 'pending_email_verification' THEN 'active' ELSE status END,
    updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, verifiedAt)
	if err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}

	return nil
}

func (r *SessionRepository) Create(ctx context.Context, session *domain.Session) error {
	const query = `
INSERT INTO sessions (
	user_id,
	refresh_token_hash,
	user_agent,
	ip_address,
	expires_at,
	last_used_at,
	revoked_at
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		session.UserID,
		session.RefreshTokenHash,
		nullIfEmpty(session.UserAgent),
		nullIfEmpty(session.IPAddress),
		session.ExpiresAt,
		session.LastUsedAt,
		session.RevokedAt,
	).Scan(&session.ID, &session.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "sessions_refresh_token_hash_key") {
			return apperrors.Conflict("session token conflict")
		}

		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (r *SessionRepository) GetByID(ctx context.Context, sessionID uuid.UUID) (*domain.Session, error) {
	const query = `
SELECT
	id,
	user_id,
	refresh_token_hash,
	COALESCE(user_agent, ''),
	COALESCE(ip_address, ''),
	expires_at,
	last_used_at,
	revoked_at,
	created_at
FROM sessions
WHERE id = $1;
`

	return scanSession(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, sessionID))
}

func (r *SessionRepository) GetByRefreshTokenHash(ctx context.Context, tokenHash string) (*domain.Session, error) {
	const query = `
SELECT
	id,
	user_id,
	refresh_token_hash,
	COALESCE(user_agent, ''),
	COALESCE(ip_address, ''),
	expires_at,
	last_used_at,
	revoked_at,
	created_at
FROM sessions
WHERE refresh_token_hash = $1;
`

	return scanSession(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, tokenHash))
}

func (r *SessionRepository) GetByRefreshTokenHashForUpdate(ctx context.Context, tokenHash string) (*domain.Session, error) {
	const query = `
SELECT
	id,
	user_id,
	refresh_token_hash,
	COALESCE(user_agent, ''),
	COALESCE(ip_address, ''),
	expires_at,
	last_used_at,
	revoked_at,
	created_at
FROM sessions
WHERE refresh_token_hash = $1
FOR UPDATE;
`

	return scanSession(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, tokenHash))
}

func (r *SessionRepository) ListActiveByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Session, error) {
	const query = `
SELECT
	id,
	user_id,
	refresh_token_hash,
	COALESCE(user_agent, ''),
	COALESCE(ip_address, ''),
	expires_at,
	last_used_at,
	revoked_at,
	created_at
FROM sessions
WHERE user_id = $1
  AND revoked_at IS NULL
  AND expires_at > NOW()
ORDER BY created_at DESC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list active sessions: %w", err)
	}
	defer rows.Close()

	var sessions []domain.Session
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}

		sessions = append(sessions, *session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active sessions: %w", err)
	}

	return sessions, nil
}

func (r *SessionRepository) RevokeByID(ctx context.Context, sessionID uuid.UUID, revokedAt time.Time) error {
	const query = `
UPDATE sessions
SET revoked_at = $2
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, sessionID, revokedAt)
	if err != nil {
		return fmt.Errorf("revoke session by id: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("session not found")
	}

	return nil
}

func (r *SessionRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	const query = `
UPDATE sessions
SET revoked_at = $2
WHERE user_id = $1
  AND revoked_at IS NULL;
`

	if _, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, revokedAt); err != nil {
		return fmt.Errorf("revoke all sessions by user id: %w", err)
	}

	return nil
}

func (r *SessionRepository) RevokeAllExceptByUserID(ctx context.Context, userID uuid.UUID, exceptSessionID uuid.UUID, revokedAt time.Time) error {
	const query = `
UPDATE sessions
SET revoked_at = $3
WHERE user_id = $1
  AND revoked_at IS NULL
  AND id <> $2;
`

	if _, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, exceptSessionID, revokedAt); err != nil {
		return fmt.Errorf("revoke all sessions except current by user id: %w", err)
	}

	return nil
}

func (r *PasswordResetTokenRepository) Create(ctx context.Context, token *domain.PasswordResetToken) error {
	const query = `
INSERT INTO password_reset_tokens (
	user_id,
	token_hash,
	expires_at,
	used_at
) VALUES ($1, $2, $3, $4)
RETURNING id, created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		token.UsedAt,
	).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "password_reset_tokens_token_hash_key") {
			return apperrors.Conflict("password reset token conflict")
		}

		return fmt.Errorf("create password reset token: %w", err)
	}

	return nil
}

func (r *PasswordResetTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	const query = `
SELECT
	id,
	user_id,
	token_hash,
	expires_at,
	used_at,
	created_at
FROM password_reset_tokens
WHERE token_hash = $1;
`

	return scanPasswordResetToken(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, tokenHash))
}

func (r *PasswordResetTokenRepository) MarkUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error {
	const query = `
UPDATE password_reset_tokens
SET used_at = $2
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, tokenID, usedAt)
	if err != nil {
		return fmt.Errorf("mark password reset token used: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("password reset token not found")
	}

	return nil
}

func (r *EmailVerificationTokenRepository) Create(ctx context.Context, token *domain.EmailVerificationToken) error {
	const query = `
INSERT INTO email_verification_tokens (
	user_id,
	token_hash,
	expires_at,
	used_at
) VALUES ($1, $2, $3, $4)
RETURNING id, created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		token.UsedAt,
	).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "email_verification_tokens_token_hash_key") {
			return apperrors.Conflict("email verification token conflict")
		}

		return fmt.Errorf("create email verification token: %w", err)
	}

	return nil
}

func (r *EmailVerificationTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error) {
	const query = `
SELECT
	id,
	user_id,
	token_hash,
	expires_at,
	used_at,
	created_at
FROM email_verification_tokens
WHERE token_hash = $1;
`

	return scanEmailVerificationToken(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, tokenHash))
}

func (r *EmailVerificationTokenRepository) MarkUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error {
	const query = `
UPDATE email_verification_tokens
SET used_at = $2
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, tokenID, usedAt)
	if err != nil {
		return fmt.Errorf("mark email verification token used: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("email verification token not found")
	}

	return nil
}

func (r *TwoFactorRepository) GetSettingsByUserID(ctx context.Context, userID uuid.UUID) (*domain.TwoFactorSettings, error) {
	const query = `
SELECT
	user_id,
	totp_secret_encrypted,
	enabled,
	created_at,
	updated_at,
	enabled_at
FROM user_two_factor_settings
WHERE user_id = $1;
`

	return scanTwoFactorSettings(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID))
}

func (r *TwoFactorRepository) UpsertSettings(ctx context.Context, settings *domain.TwoFactorSettings) error {
	const query = `
INSERT INTO user_two_factor_settings (
	user_id,
	totp_secret_encrypted,
	enabled,
	enabled_at
) VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id) DO UPDATE
SET totp_secret_encrypted = EXCLUDED.totp_secret_encrypted,
    enabled = EXCLUDED.enabled,
    enabled_at = EXCLUDED.enabled_at,
    updated_at = NOW()
RETURNING created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		settings.UserID,
		settings.TOTPSecretEncrypted,
		settings.Enabled,
		settings.EnabledAt,
	).Scan(&settings.CreatedAt, &settings.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert two factor settings: %w", err)
	}
	return nil
}

func (r *TwoFactorRepository) EnableSettings(ctx context.Context, userID uuid.UUID, enabledAt time.Time) error {
	const query = `
UPDATE user_two_factor_settings
SET enabled = TRUE,
    enabled_at = $2,
    updated_at = NOW()
WHERE user_id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, enabledAt)
	if err != nil {
		return fmt.Errorf("enable two factor settings: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("two-factor setup not found")
	}
	return nil
}

func (r *TwoFactorRepository) DisableSettings(ctx context.Context, userID uuid.UUID) error {
	const query = `
UPDATE user_two_factor_settings
SET enabled = FALSE,
    enabled_at = NULL,
    updated_at = NOW()
WHERE user_id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("disable two factor settings: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("two-factor setup not found")
	}
	return nil
}

func (r *TwoFactorRepository) CreateLoginToken(ctx context.Context, token *domain.TwoFactorLoginToken) error {
	const query = `
INSERT INTO two_factor_login_tokens (
	user_id,
	token_hash,
	expires_at,
	used_at
) VALUES ($1, $2, $3, $4)
RETURNING id, created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		token.UsedAt,
	).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "two_factor_login_tokens_token_hash_key") {
			return apperrors.Conflict("two-factor login token conflict")
		}
		return fmt.Errorf("create two factor login token: %w", err)
	}
	return nil
}

func (r *TwoFactorRepository) GetLoginTokenByHashForUpdate(ctx context.Context, tokenHash string) (*domain.TwoFactorLoginToken, error) {
	const query = `
SELECT
	id,
	user_id,
	token_hash,
	expires_at,
	used_at,
	created_at
FROM two_factor_login_tokens
WHERE token_hash = $1
FOR UPDATE;
`

	return scanTwoFactorLoginToken(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, tokenHash))
}

func (r *TwoFactorRepository) MarkLoginTokenUsed(ctx context.Context, tokenID uuid.UUID, usedAt time.Time) error {
	const query = `
UPDATE two_factor_login_tokens
SET used_at = $2
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, tokenID, usedAt)
	if err != nil {
		return fmt.Errorf("mark two factor login token used: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("two-factor login token not found")
	}
	return nil
}

type userScanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner userScanner) (*domain.User, error) {
	var user domain.User
	var emailVerifiedAt pgtype.Timestamptz
	var lastLoginAt pgtype.Timestamptz
	var googleSubjectID pgtype.Text
	var avatarFileID pgtype.UUID
	var fileID pgtype.UUID
	var fileOwnerUserID pgtype.UUID
	var fileSize pgtype.Int8
	var fileCreatedAt pgtype.Timestamptz
	var avatarFile domain.File

	if err := scanner.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
		&googleSubjectID,
		&avatarFileID,
		&user.AvatarURL,
		&fileID,
		&fileOwnerUserID,
		&avatarFile.OriginalName,
		&avatarFile.StoredName,
		&avatarFile.StoragePath,
		&avatarFile.MimeType,
		&fileSize,
		&avatarFile.Purpose,
		&fileCreatedAt,
		&emailVerifiedAt,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user not found")
		}

		return nil, fmt.Errorf("scan user: %w", err)
	}

	if googleSubjectID.Valid {
		user.GoogleSubjectID = &googleSubjectID.String
	}
	user.AvatarFileID = uuidPtrFromPGUUID(avatarFileID)
	if fileID.Valid {
		user.AvatarFile = &avatarFile
		if id := uuidPtrFromPGUUID(fileID); id != nil {
			user.AvatarFile.ID = *id
		}
		if ownerID := uuidPtrFromPGUUID(fileOwnerUserID); ownerID != nil {
			user.AvatarFile.OwnerUserID = *ownerID
		}
		if fileSize.Valid {
			user.AvatarFile.SizeBytes = fileSize.Int64
		}
		if fileCreatedAt.Valid {
			user.AvatarFile.CreatedAt = fileCreatedAt.Time
		}
	}
	user.EmailVerifiedAt = timestamptzPtr(emailVerifiedAt)
	user.LastLoginAt = timestamptzPtr(lastLoginAt)

	return &user, nil
}

type sessionScanner interface {
	Scan(dest ...any) error
}

func scanSession(scanner sessionScanner) (*domain.Session, error) {
	var session domain.Session
	var lastUsedAt pgtype.Timestamptz
	var revokedAt pgtype.Timestamptz

	if err := scanner.Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshTokenHash,
		&session.UserAgent,
		&session.IPAddress,
		&session.ExpiresAt,
		&lastUsedAt,
		&revokedAt,
		&session.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("session not found")
		}

		return nil, fmt.Errorf("scan session: %w", err)
	}

	session.LastUsedAt = timestamptzPtr(lastUsedAt)
	session.RevokedAt = timestamptzPtr(revokedAt)

	return &session, nil
}

func scanPasswordResetToken(scanner sessionScanner) (*domain.PasswordResetToken, error) {
	var token domain.PasswordResetToken
	var usedAt pgtype.Timestamptz

	if err := scanner.Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&usedAt,
		&token.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("password reset token not found")
		}

		return nil, fmt.Errorf("scan password reset token: %w", err)
	}

	token.UsedAt = timestamptzPtr(usedAt)
	return &token, nil
}

func scanEmailVerificationToken(scanner sessionScanner) (*domain.EmailVerificationToken, error) {
	var token domain.EmailVerificationToken
	var usedAt pgtype.Timestamptz

	if err := scanner.Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&usedAt,
		&token.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("email verification token not found")
		}

		return nil, fmt.Errorf("scan email verification token: %w", err)
	}

	token.UsedAt = timestamptzPtr(usedAt)
	return &token, nil
}

func scanTwoFactorSettings(scanner sessionScanner) (*domain.TwoFactorSettings, error) {
	var settings domain.TwoFactorSettings
	var enabledAt pgtype.Timestamptz

	if err := scanner.Scan(
		&settings.UserID,
		&settings.TOTPSecretEncrypted,
		&settings.Enabled,
		&settings.CreatedAt,
		&settings.UpdatedAt,
		&enabledAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("two-factor setup not found")
		}
		return nil, fmt.Errorf("scan two factor settings: %w", err)
	}

	settings.EnabledAt = timestamptzPtr(enabledAt)
	return &settings, nil
}

func scanTwoFactorLoginToken(scanner sessionScanner) (*domain.TwoFactorLoginToken, error) {
	var token domain.TwoFactorLoginToken
	var usedAt pgtype.Timestamptz

	if err := scanner.Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&usedAt,
		&token.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("two-factor login token not found")
		}
		return nil, fmt.Errorf("scan two factor login token: %w", err)
	}

	token.UsedAt = timestamptzPtr(usedAt)
	return &token, nil
}

func timestamptzPtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}

	out := value.Time
	return &out
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" && (constraint == "" || pgErr.ConstraintName == constraint)
	}

	return false
}
