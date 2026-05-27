package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type FileRepository struct {
	pool *pgxpool.Pool
}

func NewFileRepository(pool *pgxpool.Pool) *FileRepository {
	return &FileRepository{pool: pool}
}

func (r *FileRepository) Create(ctx context.Context, file *domain.File) error {
	const query = `
INSERT INTO files (
	id,
	owner_user_id,
	original_name,
	stored_name,
	storage_path,
	mime_type,
	size_bytes,
	purpose
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING created_at;
`

	if file.ID == uuid.Nil {
		file.ID = uuid.New()
	}

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		file.ID,
		file.OwnerUserID,
		file.OriginalName,
		file.StoredName,
		file.StoragePath,
		file.MimeType,
		file.SizeBytes,
		file.Purpose,
	).Scan(&file.CreatedAt)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}

	return nil
}

func (r *FileRepository) GetByID(ctx context.Context, fileID uuid.UUID) (*domain.File, error) {
	const query = `
SELECT
	id,
	owner_user_id,
	original_name,
	stored_name,
	storage_path,
	mime_type,
	size_bytes,
	purpose,
	created_at
FROM files
WHERE id = $1;
`

	return scanFile(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, fileID))
}

func (r *FileRepository) IsUsedByCompanyApplication(ctx context.Context, fileID uuid.UUID, companyID uuid.UUID) (bool, error) {
	const query = `
SELECT EXISTS (
	SELECT 1
	FROM applications a
	JOIN vacancies v ON v.id = a.vacancy_id
	WHERE a.resume_file_id = $1
	  AND v.company_id = $2
);
`

	var exists bool
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, fileID, companyID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check company file access: %w", err)
	}

	return exists, nil
}

func scanFile(scanner rowScanner) (*domain.File, error) {
	var file domain.File
	err := scanner.Scan(
		&file.ID,
		&file.OwnerUserID,
		&file.OriginalName,
		&file.StoredName,
		&file.StoragePath,
		&file.MimeType,
		&file.SizeBytes,
		&file.Purpose,
		&file.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("file not found")
		}
		return nil, fmt.Errorf("scan file: %w", err)
	}

	return &file, nil
}
