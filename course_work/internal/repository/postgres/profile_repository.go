package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type CandidateProfileRepository struct {
	pool *pgxpool.Pool
}

type RecruiterProfileRepository struct {
	pool *pgxpool.Pool
}

type CompanyRepository struct {
	pool *pgxpool.Pool
}

func NewCandidateProfileRepository(pool *pgxpool.Pool) *CandidateProfileRepository {
	return &CandidateProfileRepository{pool: pool}
}

func NewRecruiterProfileRepository(pool *pgxpool.Pool) *RecruiterProfileRepository {
	return &RecruiterProfileRepository{pool: pool}
}

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

func (r *CandidateProfileRepository) Create(ctx context.Context, profile *domain.CandidateProfile) error {
	const query = `
INSERT INTO candidate_profiles (
	user_id,
	first_name,
	last_name,
	headline,
	bio,
	phone,
	city,
	country,
	current_title,
	years_experience,
	expected_salary_min,
	expected_salary_max,
	salary_currency,
	linkedin_url,
	portfolio_url
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		nullIfEmpty(profile.Headline),
		nullIfEmpty(profile.Bio),
		nullIfEmpty(profile.Phone),
		nullIfEmpty(profile.City),
		nullIfEmpty(profile.Country),
		nullIfEmpty(profile.CurrentTitle),
		profile.YearsExperience,
		profile.ExpectedSalaryMin,
		profile.ExpectedSalaryMax,
		nullIfEmpty(profile.SalaryCurrency),
		nullIfEmpty(profile.LinkedInURL),
		nullIfEmpty(profile.PortfolioURL),
	).Scan(&profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create candidate profile: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.CandidateProfile, error) {
	const query = `
SELECT
	user_id,
	first_name,
	last_name,
	COALESCE(headline, ''),
	COALESCE(bio, ''),
	COALESCE(phone, ''),
	COALESCE(city, ''),
	COALESCE(country, ''),
	COALESCE(current_title, ''),
	years_experience,
	expected_salary_min,
	expected_salary_max,
	COALESCE(salary_currency, ''),
	COALESCE(linkedin_url, ''),
	COALESCE(portfolio_url, ''),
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
	cp.resume_file_id,
	f.id,
	f.owner_user_id,
	COALESCE(f.original_name, ''),
	COALESCE(f.stored_name, ''),
	COALESCE(f.storage_path, ''),
	COALESCE(f.mime_type, ''),
	f.size_bytes,
	COALESCE(f.purpose, ''),
	f.created_at,
	cp.created_at,
	cp.updated_at
FROM candidate_profiles cp
JOIN users u ON u.id = cp.user_id
LEFT JOIN files af ON af.id = u.avatar_file_id
LEFT JOIN files f ON f.id = cp.resume_file_id
WHERE cp.user_id = $1;
`

	var profile domain.CandidateProfile
	var (
		resumeFileID    pgtype.UUID
		avatarFileID    pgtype.UUID
		avatarID        pgtype.UUID
		avatarOwnerID   pgtype.UUID
		avatarSize      pgtype.Int8
		avatarCreatedAt pgtype.Timestamptz
		avatarFile      domain.File
		fileID          pgtype.UUID
		fileOwnerUserID pgtype.UUID
		fileSize        pgtype.Int8
		fileCreatedAt   pgtype.Timestamptz
		file            domain.File
	)
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.FirstName,
		&profile.LastName,
		&profile.Headline,
		&profile.Bio,
		&profile.Phone,
		&profile.City,
		&profile.Country,
		&profile.CurrentTitle,
		&profile.YearsExperience,
		&profile.ExpectedSalaryMin,
		&profile.ExpectedSalaryMax,
		&profile.SalaryCurrency,
		&profile.LinkedInURL,
		&profile.PortfolioURL,
		&avatarFileID,
		&profile.AvatarURL,
		&avatarID,
		&avatarOwnerID,
		&avatarFile.OriginalName,
		&avatarFile.StoredName,
		&avatarFile.StoragePath,
		&avatarFile.MimeType,
		&avatarSize,
		&avatarFile.Purpose,
		&avatarCreatedAt,
		&resumeFileID,
		&fileID,
		&fileOwnerUserID,
		&file.OriginalName,
		&file.StoredName,
		&file.StoragePath,
		&file.MimeType,
		&fileSize,
		&file.Purpose,
		&fileCreatedAt,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("профіль кандидата не знайдено")
		}

		return nil, fmt.Errorf("get candidate profile by user id: %w", err)
	}

	profile.AvatarFileID = uuidPtrFromPGUUID(avatarFileID)
	if avatarID.Valid {
		profile.AvatarFile = &avatarFile
		if id := uuidPtrFromPGUUID(avatarID); id != nil {
			profile.AvatarFile.ID = *id
		}
		if ownerID := uuidPtrFromPGUUID(avatarOwnerID); ownerID != nil {
			profile.AvatarFile.OwnerUserID = *ownerID
		}
		if avatarSize.Valid {
			profile.AvatarFile.SizeBytes = avatarSize.Int64
		}
		if avatarCreatedAt.Valid {
			profile.AvatarFile.CreatedAt = avatarCreatedAt.Time
		}
	}
	profile.ResumeFileID = uuidPtrFromPGUUID(resumeFileID)
	if fileID.Valid {
		profile.ResumeFile = &file
		if id := uuidPtrFromPGUUID(fileID); id != nil {
			profile.ResumeFile.ID = *id
		}
		if ownerID := uuidPtrFromPGUUID(fileOwnerUserID); ownerID != nil {
			profile.ResumeFile.OwnerUserID = *ownerID
		}
		if fileSize.Valid {
			profile.ResumeFile.SizeBytes = fileSize.Int64
		}
		if fileCreatedAt.Valid {
			profile.ResumeFile.CreatedAt = fileCreatedAt.Time
		}
	}

	return &profile, nil
}

func (r *CandidateProfileRepository) Update(ctx context.Context, profile *domain.CandidateProfile) error {
	const query = `
UPDATE candidate_profiles
SET first_name = $2,
    last_name = $3,
    headline = $4,
    bio = $5,
    phone = $6,
    city = $7,
    country = $8,
    current_title = $9,
    years_experience = $10,
    expected_salary_min = $11,
    expected_salary_max = $12,
    salary_currency = $13,
    linkedin_url = $14,
    portfolio_url = $15
WHERE user_id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		nullIfEmpty(profile.Headline),
		nullIfEmpty(profile.Bio),
		nullIfEmpty(profile.Phone),
		nullIfEmpty(profile.City),
		nullIfEmpty(profile.Country),
		nullIfEmpty(profile.CurrentTitle),
		profile.YearsExperience,
		profile.ExpectedSalaryMin,
		profile.ExpectedSalaryMax,
		nullIfEmpty(profile.SalaryCurrency),
		nullIfEmpty(profile.LinkedInURL),
		nullIfEmpty(profile.PortfolioURL),
	).Scan(&profile.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("профіль кандидата не знайдено")
		}

		return fmt.Errorf("update candidate profile: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) SetResumeFileID(ctx context.Context, userID uuid.UUID, fileID uuid.UUID) error {
	const query = `
UPDATE candidate_profiles
SET resume_file_id = $2
WHERE user_id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, fileID)
	if err != nil {
		return fmt.Errorf("set candidate resume file: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("профіль кандидата не знайдено")
	}

	return nil
}

func (r *CandidateProfileRepository) ListSkills(ctx context.Context, userID uuid.UUID) ([]domain.CandidateSkill, error) {
	const query = `
SELECT id, candidate_user_id, name, created_at
FROM candidate_skills
WHERE candidate_user_id = $1
ORDER BY lower(name) ASC, created_at ASC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list candidate skills: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CandidateSkill, 0)
	for rows.Next() {
		var item domain.CandidateSkill
		if err := rows.Scan(&item.ID, &item.CandidateUserID, &item.Name, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan candidate skill: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate skills: %w", err)
	}

	return items, nil
}

func (r *CandidateProfileRepository) CreateSkill(ctx context.Context, skill *domain.CandidateSkill) error {
	const query = `
INSERT INTO candidate_skills (candidate_user_id, name)
VALUES ($1, $2)
RETURNING id, created_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, skill.CandidateUserID, skill.Name).Scan(&skill.ID, &skill.CreatedAt)
	if err != nil {
		if isUniqueViolation(err, "idx_candidate_skills_user_name_unique") {
			return apperrors.Conflict("навичка вже існує")
		}
		return fmt.Errorf("create candidate skill: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) DeleteSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) error {
	const query = `DELETE FROM candidate_skills WHERE id = $1 AND candidate_user_id = $2;`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, skillID, userID)
	if err != nil {
		return fmt.Errorf("delete candidate skill: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("навичку не знайдено")
	}

	return nil
}

func (r *CandidateProfileRepository) ListExperience(ctx context.Context, userID uuid.UUID) ([]domain.CandidateExperience, error) {
	const query = `
SELECT id, candidate_user_id, title, company, COALESCE(start_date, ''), COALESCE(end_date, ''), COALESCE(description, ''), created_at, updated_at
FROM candidate_experiences
WHERE candidate_user_id = $1
ORDER BY created_at DESC, id DESC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list candidate experience: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CandidateExperience, 0)
	for rows.Next() {
		var item domain.CandidateExperience
		if err := rows.Scan(&item.ID, &item.CandidateUserID, &item.Title, &item.Company, &item.StartDate, &item.EndDate, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan candidate experience: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate experience: %w", err)
	}

	return items, nil
}

func (r *CandidateProfileRepository) CreateExperience(ctx context.Context, experience *domain.CandidateExperience) error {
	const query = `
INSERT INTO candidate_experiences (candidate_user_id, title, company, start_date, end_date, description)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		experience.CandidateUserID,
		experience.Title,
		experience.Company,
		nullIfEmpty(experience.StartDate),
		nullIfEmpty(experience.EndDate),
		nullIfEmpty(experience.Description),
	).Scan(&experience.ID, &experience.CreatedAt, &experience.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create candidate experience: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) UpdateExperience(ctx context.Context, experience *domain.CandidateExperience) error {
	const query = `
UPDATE candidate_experiences
SET title = $3,
    company = $4,
    start_date = $5,
    end_date = $6,
    description = $7
WHERE id = $1 AND candidate_user_id = $2
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		experience.ID,
		experience.CandidateUserID,
		experience.Title,
		experience.Company,
		nullIfEmpty(experience.StartDate),
		nullIfEmpty(experience.EndDate),
		nullIfEmpty(experience.Description),
	).Scan(&experience.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("досвід не знайдено")
		}
		return fmt.Errorf("update candidate experience: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) DeleteExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) error {
	const query = `DELETE FROM candidate_experiences WHERE id = $1 AND candidate_user_id = $2;`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, experienceID, userID)
	if err != nil {
		return fmt.Errorf("delete candidate experience: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("досвід не знайдено")
	}

	return nil
}

func (r *CandidateProfileRepository) ListEducation(ctx context.Context, userID uuid.UUID) ([]domain.CandidateEducation, error) {
	const query = `
SELECT id, candidate_user_id, institution, degree, COALESCE(field_of_study, ''), start_year, end_year, created_at, updated_at
FROM candidate_education
WHERE candidate_user_id = $1
ORDER BY created_at DESC, id DESC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list candidate education: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CandidateEducation, 0)
	for rows.Next() {
		var (
			item      domain.CandidateEducation
			startYear pgtype.Int4
			endYear   pgtype.Int4
		)
		if err := rows.Scan(&item.ID, &item.CandidateUserID, &item.Institution, &item.Degree, &item.FieldOfStudy, &startYear, &endYear, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan candidate education: %w", err)
		}
		item.StartYear = intPtrFromInt4(startYear)
		item.EndYear = intPtrFromInt4(endYear)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate education: %w", err)
	}

	return items, nil
}

func (r *CandidateProfileRepository) CreateEducation(ctx context.Context, education *domain.CandidateEducation) error {
	const query = `
INSERT INTO candidate_education (candidate_user_id, institution, degree, field_of_study, start_year, end_year)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		education.CandidateUserID,
		education.Institution,
		education.Degree,
		nullIfEmpty(education.FieldOfStudy),
		education.StartYear,
		education.EndYear,
	).Scan(&education.ID, &education.CreatedAt, &education.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create candidate education: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) UpdateEducation(ctx context.Context, education *domain.CandidateEducation) error {
	const query = `
UPDATE candidate_education
SET institution = $3,
    degree = $4,
    field_of_study = $5,
    start_year = $6,
    end_year = $7
WHERE id = $1 AND candidate_user_id = $2
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		education.ID,
		education.CandidateUserID,
		education.Institution,
		education.Degree,
		nullIfEmpty(education.FieldOfStudy),
		education.StartYear,
		education.EndYear,
	).Scan(&education.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("освіту не знайдено")
		}
		return fmt.Errorf("update candidate education: %w", err)
	}

	return nil
}

func (r *CandidateProfileRepository) DeleteEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) error {
	const query = `DELETE FROM candidate_education WHERE id = $1 AND candidate_user_id = $2;`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, educationID, userID)
	if err != nil {
		return fmt.Errorf("delete candidate education: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("освіту не знайдено")
	}

	return nil
}

func (r *RecruiterProfileRepository) Create(ctx context.Context, profile *domain.RecruiterProfile) error {
	const query = `
INSERT INTO recruiter_profiles (
	user_id,
	company_id,
	first_name,
	last_name,
	job_title,
	phone
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.CompanyID,
		profile.FirstName,
		profile.LastName,
		nullIfEmpty(profile.JobTitle),
		nullIfEmpty(profile.Phone),
	).Scan(&profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create recruiter profile: %w", err)
	}

	return nil
}

func (r *RecruiterProfileRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.RecruiterProfile, error) {
	const query = `
SELECT
	rp.user_id,
	rp.company_id,
	rp.first_name,
	rp.last_name,
	COALESCE(rp.job_title, ''),
	COALESCE(rp.phone, ''),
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
	rp.created_at,
	rp.updated_at
FROM recruiter_profiles rp
JOIN users u ON u.id = rp.user_id
LEFT JOIN files af ON af.id = u.avatar_file_id
WHERE rp.user_id = $1;
`

	var profile domain.RecruiterProfile
	var (
		avatarFileID    pgtype.UUID
		avatarID        pgtype.UUID
		avatarOwnerID   pgtype.UUID
		avatarSize      pgtype.Int8
		avatarCreatedAt pgtype.Timestamptz
		avatarFile      domain.File
	)
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.CompanyID,
		&profile.FirstName,
		&profile.LastName,
		&profile.JobTitle,
		&profile.Phone,
		&avatarFileID,
		&profile.AvatarURL,
		&avatarID,
		&avatarOwnerID,
		&avatarFile.OriginalName,
		&avatarFile.StoredName,
		&avatarFile.StoragePath,
		&avatarFile.MimeType,
		&avatarSize,
		&avatarFile.Purpose,
		&avatarCreatedAt,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("профіль рекрутера не знайдено")
		}

		return nil, fmt.Errorf("get recruiter profile by user id: %w", err)
	}

	profile.AvatarFileID = uuidPtrFromPGUUID(avatarFileID)
	if avatarID.Valid {
		profile.AvatarFile = &avatarFile
		if id := uuidPtrFromPGUUID(avatarID); id != nil {
			profile.AvatarFile.ID = *id
		}
		if ownerID := uuidPtrFromPGUUID(avatarOwnerID); ownerID != nil {
			profile.AvatarFile.OwnerUserID = *ownerID
		}
		if avatarSize.Valid {
			profile.AvatarFile.SizeBytes = avatarSize.Int64
		}
		if avatarCreatedAt.Valid {
			profile.AvatarFile.CreatedAt = avatarCreatedAt.Time
		}
	}
	return &profile, nil
}

func (r *RecruiterProfileRepository) Update(ctx context.Context, profile *domain.RecruiterProfile) error {
	const query = `
UPDATE recruiter_profiles
SET first_name = $2,
    last_name = $3,
    job_title = $4,
    phone = $5
WHERE user_id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		nullIfEmpty(profile.JobTitle),
		nullIfEmpty(profile.Phone),
	).Scan(&profile.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("профіль рекрутера не знайдено")
		}

		return fmt.Errorf("update recruiter profile: %w", err)
	}

	return nil
}

func (r *CompanyRepository) Create(ctx context.Context, company *domain.Company) error {
	const query = `
INSERT INTO companies (
	name,
	slug,
	description,
	website_url,
	industry,
	size_range,
	country,
	city,
	status,
	created_by_user_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		company.Name,
		company.Slug,
		nullIfEmpty(company.Description),
		nullIfEmpty(company.WebsiteURL),
		nullIfEmpty(company.Industry),
		nullIfEmpty(company.SizeRange),
		nullIfEmpty(company.Country),
		nullIfEmpty(company.City),
		company.Status,
		company.CreatedByUserID,
	).Scan(&company.ID, &company.CreatedAt, &company.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "companies_slug_key") {
			return apperrors.Conflict("slug компанії вже існує")
		}

		return fmt.Errorf("create company: %w", err)
	}

	return nil
}

func (r *CompanyRepository) GetByCreatedByUserID(ctx context.Context, userID uuid.UUID) (*domain.Company, error) {
	const query = `
SELECT
	c.id,
	c.name,
	c.slug,
	COALESCE(c.description, ''),
	COALESCE(c.website_url, ''),
	COALESCE(c.industry, ''),
	COALESCE(c.size_range, ''),
	COALESCE(c.country, ''),
	COALESCE(c.city, ''),
	c.status,
	COALESCE(c.logo_url, ''),
	c.created_by_user_id,
	(SELECT COUNT(*) FROM vacancies v WHERE v.company_id = c.id AND v.status = 'published') AS open_vacancies_count,
	c.created_at,
	c.updated_at
FROM companies c
WHERE c.created_by_user_id = $1;
`

	return scanCompany(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID), "get company by owner user id")
}

func (r *CompanyRepository) GetByID(ctx context.Context, companyID uuid.UUID) (*domain.Company, error) {
	const query = `
SELECT
	c.id,
	c.name,
	c.slug,
	COALESCE(c.description, ''),
	COALESCE(c.website_url, ''),
	COALESCE(c.industry, ''),
	COALESCE(c.size_range, ''),
	COALESCE(c.country, ''),
	COALESCE(c.city, ''),
	c.status,
	COALESCE(c.logo_url, ''),
	c.created_by_user_id,
	(SELECT COUNT(*) FROM vacancies v WHERE v.company_id = c.id AND v.status = 'published') AS open_vacancies_count,
	c.created_at,
	c.updated_at
FROM companies c
WHERE c.id = $1
  AND c.status = 'active';
`

	return scanCompany(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, companyID), "get company by id")
}

func (r *CompanyRepository) ListPublic(ctx context.Context, params domain.CompanyListParams) ([]domain.Company, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, "c.status = 'active'")
	if queryText := strings.TrimSpace(params.Query); queryText != "" {
		patternIdx := addArg("%" + queryText + "%")
		conditions = append(conditions, fmt.Sprintf("(c.name ILIKE $%[1]d OR COALESCE(c.description, '') ILIKE $%[1]d OR COALESCE(c.industry, '') ILIKE $%[1]d)", patternIdx))
	}
	if location := strings.TrimSpace(params.Location); location != "" {
		patternIdx := addArg("%" + location + "%")
		conditions = append(conditions, fmt.Sprintf("(COALESCE(c.city, '') ILIKE $%[1]d OR COALESCE(c.country, '') ILIKE $%[1]d)", patternIdx))
	}
	if industry := strings.TrimSpace(params.Industry); industry != "" {
		conditions = append(conditions, fmt.Sprintf("COALESCE(c.industry, '') ILIKE $%d", addArg("%"+industry+"%")))
	}
	if sizeRange := strings.TrimSpace(params.SizeRange); sizeRange != "" {
		conditions = append(conditions, fmt.Sprintf("COALESCE(c.size_range, '') = $%d", addArg(sizeRange)))
	}

	query := `
SELECT
	c.id,
	c.name,
	c.slug,
	COALESCE(c.description, ''),
	COALESCE(c.website_url, ''),
	COALESCE(c.industry, ''),
	COALESCE(c.size_range, ''),
	COALESCE(c.country, ''),
	COALESCE(c.city, ''),
	c.status,
	COALESCE(c.logo_url, ''),
	c.created_by_user_id,
	(SELECT COUNT(*) FROM vacancies v WHERE v.company_id = c.id AND v.status = 'published') AS open_vacancies_count,
	c.created_at,
	c.updated_at
FROM companies c
WHERE ` + strings.Join(conditions, " AND ") + `
ORDER BY open_vacancies_count DESC, lower(c.name) ASC
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list public companies: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Company, 0)
	for rows.Next() {
		item, err := scanCompany(rows, "scan public company")
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate public companies: %w", err)
	}

	return items, nil
}

func (r *CompanyRepository) Update(ctx context.Context, company *domain.Company) error {
	const query = `
UPDATE companies
SET name = $2,
    slug = $3,
    description = $4,
    website_url = $5,
    industry = $6,
    size_range = $7,
    country = $8,
    city = $9,
    logo_url = $10
WHERE id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		company.ID,
		company.Name,
		company.Slug,
		nullIfEmpty(company.Description),
		nullIfEmpty(company.WebsiteURL),
		nullIfEmpty(company.Industry),
		nullIfEmpty(company.SizeRange),
		nullIfEmpty(company.Country),
		nullIfEmpty(company.City),
		nullIfEmpty(company.LogoURL),
	).Scan(&company.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "companies_slug_key") {
			return apperrors.Conflict("slug компанії вже існує")
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("компанію не знайдено")
		}

		return fmt.Errorf("update company: %w", err)
	}

	return nil
}

func (r *CompanyRepository) SetLogoURL(ctx context.Context, companyID uuid.UUID, logoURL string) error {
	const query = `
UPDATE companies
SET logo_url = $2,
    updated_at = NOW()
WHERE id = $1;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, companyID, nullIfEmpty(logoURL))
	if err != nil {
		return fmt.Errorf("set company logo url: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("компанію не знайдено")
	}
	return nil
}

func (r *CompanyRepository) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	const query = `
SELECT EXISTS (
    SELECT 1
    FROM companies
    WHERE slug = $1
);
`

	var exists bool
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("check company slug existence: %w", err)
	}

	return exists, nil
}

func scanCompany(scanner rowScanner, contextMessage string) (*domain.Company, error) {
	var company domain.Company
	if err := scanner.Scan(
		&company.ID,
		&company.Name,
		&company.Slug,
		&company.Description,
		&company.WebsiteURL,
		&company.Industry,
		&company.SizeRange,
		&company.Country,
		&company.City,
		&company.Status,
		&company.LogoURL,
		&company.CreatedByUserID,
		&company.OpenVacanciesCount,
		&company.CreatedAt,
		&company.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("компанію не знайдено")
		}
		return nil, fmt.Errorf("%s: %w", contextMessage, err)
	}
	return &company, nil
}
