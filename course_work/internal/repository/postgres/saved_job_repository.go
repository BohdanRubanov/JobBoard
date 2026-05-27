package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type SavedJobRepository struct {
	pool *pgxpool.Pool
}

func NewSavedJobRepository(pool *pgxpool.Pool) *SavedJobRepository {
	return &SavedJobRepository{pool: pool}
}

func (r *SavedJobRepository) Create(ctx context.Context, savedJob *domain.SavedJob) error {
	const query = `
INSERT INTO saved_jobs (
	candidate_user_id,
	vacancy_id
) VALUES ($1, $2)
RETURNING created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		savedJob.CandidateUserID,
		savedJob.VacancyID,
	).Scan(&savedJob.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "saved_jobs_pkey") {
			return apperrors.Conflict("вакансію вже збережено")
		}

		return fmt.Errorf("create saved job: %w", err)
	}

	return nil
}

func (r *SavedJobRepository) Delete(ctx context.Context, candidateUserID uuid.UUID, vacancyID uuid.UUID) error {
	const query = `
DELETE FROM saved_jobs
WHERE candidate_user_id = $1
  AND vacancy_id = $2;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, candidateUserID, vacancyID)
	if err != nil {
		return fmt.Errorf("delete saved job: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("збережену вакансію не знайдено")
	}

	return nil
}

func (r *SavedJobRepository) ListByCandidateID(ctx context.Context, params domain.SavedJobListParams) ([]domain.SavedJobSummary, error) {
	query := `
SELECT
	sj.candidate_user_id,
	sj.vacancy_id,
	sj.created_at,
	v.id,
	v.title,
	v.slug,
	COALESCE(v.department, ''),
	COALESCE(v.employment_type, ''),
	COALESCE(v.workplace_type, ''),
	COALESCE(v.seniority_level, ''),
	COALESCE(v.city, ''),
	COALESCE(v.country, ''),
	v.salary_min,
	v.salary_max,
	COALESCE(v.salary_currency, ''),
	v.status,
	v.created_at,
	v.published_at,
	v.updated_at,
	c.id,
	c.name,
	c.slug,
	COALESCE(c.city, ''),
	COALESCE(c.country, '')
FROM saved_jobs sj
JOIN vacancies v ON v.id = sj.vacancy_id
JOIN companies c ON c.id = v.company_id
WHERE sj.candidate_user_id = $1
ORDER BY sj.created_at DESC, sj.vacancy_id DESC
LIMIT $2 OFFSET $3;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, params.CandidateUserID, params.Limit, params.Offset)
	if err != nil {
		return nil, fmt.Errorf("list saved jobs: %w", err)
	}
	defer rows.Close()

	items := make([]domain.SavedJobSummary, 0)
	for rows.Next() {
		item, err := scanSavedJobSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate saved jobs: %w", err)
	}

	return items, nil
}

func scanSavedJobSummary(scanner rowScanner) (*domain.SavedJobSummary, error) {
	var (
		item        domain.SavedJobSummary
		salaryMin   pgtype.Int4
		salaryMax   pgtype.Int4
		publishedAt pgtype.Timestamptz
	)

	err := scanner.Scan(
		&item.SavedJob.CandidateUserID,
		&item.SavedJob.VacancyID,
		&item.SavedJob.CreatedAt,
		&item.Vacancy.ID,
		&item.Vacancy.Title,
		&item.Vacancy.Slug,
		&item.Vacancy.Department,
		&item.Vacancy.EmploymentType,
		&item.Vacancy.WorkplaceType,
		&item.Vacancy.SeniorityLevel,
		&item.Vacancy.City,
		&item.Vacancy.Country,
		&salaryMin,
		&salaryMax,
		&item.Vacancy.SalaryCurrency,
		&item.Vacancy.Status,
		&item.Vacancy.CreatedAt,
		&publishedAt,
		&item.Vacancy.UpdatedAt,
		&item.Vacancy.Company.ID,
		&item.Vacancy.Company.Name,
		&item.Vacancy.Company.Slug,
		&item.Vacancy.Company.City,
		&item.Vacancy.Company.Country,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("збережену вакансію не знайдено")
		}
		return nil, fmt.Errorf("scan saved job summary: %w", err)
	}

	item.Vacancy.SalaryMin = intPtrFromInt4(salaryMin)
	item.Vacancy.SalaryMax = intPtrFromInt4(salaryMax)
	item.Vacancy.PublishedAt = timePtrFromTimestamptz(publishedAt)

	return &item, nil
}
