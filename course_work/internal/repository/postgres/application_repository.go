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

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

type InterviewRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

func NewInterviewRepository(pool *pgxpool.Pool) *InterviewRepository {
	return &InterviewRepository{pool: pool}
}

func (r *ApplicationRepository) Create(ctx context.Context, application *domain.Application) error {
	const query = `
INSERT INTO applications (
	vacancy_id,
	candidate_user_id,
	resume_file_id,
	cover_letter,
	stage,
	status
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, applied_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		application.VacancyID,
		application.CandidateUserID,
		application.ResumeFileID,
		nullIfEmpty(application.CoverLetter),
		application.Stage,
		application.Status,
	).Scan(&application.ID, &application.AppliedAt, &application.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "applications_one_per_candidate_per_vacancy") {
			return apperrors.Conflict("candidate has already applied to this vacancy")
		}

		return fmt.Errorf("create application: %w", err)
	}

	return nil
}

func (r *ApplicationRepository) GetByCandidateID(ctx context.Context, applicationID uuid.UUID, candidateUserID uuid.UUID) (*domain.ApplicationDetail, error) {
	query := applicationDetailSelect() + `
WHERE a.id = $1
  AND a.candidate_user_id = $2;
`

	return scanApplicationDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, applicationID, candidateUserID))
}

func (r *ApplicationRepository) GetByID(ctx context.Context, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	query := applicationDetailSelect() + `
WHERE a.id = $1;
`

	return scanApplicationDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, applicationID))
}

func (r *ApplicationRepository) GetByCandidateIDForUpdate(ctx context.Context, applicationID uuid.UUID, candidateUserID uuid.UUID) (*domain.ApplicationDetail, error) {
	query := applicationDetailSelect() + `
WHERE a.id = $1
  AND a.candidate_user_id = $2
FOR UPDATE OF a;
`

	return scanApplicationDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, applicationID, candidateUserID))
}

func (r *ApplicationRepository) GetByRecruiterCompanyID(ctx context.Context, applicationID uuid.UUID, companyID uuid.UUID) (*domain.ApplicationDetail, error) {
	query := applicationDetailSelect() + `
WHERE a.id = $1
  AND v.company_id = $2;
`

	return scanApplicationDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, applicationID, companyID))
}

func (r *ApplicationRepository) GetByRecruiterCompanyIDForUpdate(ctx context.Context, applicationID uuid.UUID, companyID uuid.UUID) (*domain.ApplicationDetail, error) {
	query := applicationDetailSelect() + `
WHERE a.id = $1
  AND v.company_id = $2
FOR UPDATE OF a;
`

	return scanApplicationDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, applicationID, companyID))
}

func (r *ApplicationRepository) ListByCandidateID(ctx context.Context, params domain.CandidateApplicationListParams) ([]domain.CandidateApplicationSummary, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, fmt.Sprintf("a.candidate_user_id = $%d", addArg(params.CandidateUserID)))
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("a.status = $%d", addArg(params.Status)))
	}
	if params.Stage != "" {
		conditions = append(conditions, fmt.Sprintf("a.stage = $%d", addArg(params.Stage)))
	}

	query := candidateApplicationSummarySelect() + `
WHERE ` + strings.Join(conditions, " AND ") + `
ORDER BY a.applied_at DESC, a.id DESC
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list candidate applications: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CandidateApplicationSummary, 0)
	for rows.Next() {
		item, err := scanCandidateApplicationSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate applications: %w", err)
	}

	return items, nil
}

func (r *ApplicationRepository) ListApplicants(ctx context.Context, params domain.RecruiterApplicantListParams) ([]domain.ApplicantSummary, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, fmt.Sprintf("a.vacancy_id = $%d", addArg(params.VacancyID)))
	conditions = append(conditions, fmt.Sprintf("v.company_id = $%d", addArg(params.CompanyID)))

	if queryText := strings.TrimSpace(params.Query); queryText != "" {
		patternIdx := addArg("%" + queryText + "%")
		conditions = append(conditions, fmt.Sprintf(
			"(cp.first_name ILIKE $%[1]d OR cp.last_name ILIKE $%[1]d OR COALESCE(cp.current_title, '') ILIKE $%[1]d OR u.email ILIKE $%[1]d)",
			patternIdx,
		))
	}
	if params.Stage != "" {
		conditions = append(conditions, fmt.Sprintf("a.stage = $%d", addArg(params.Stage)))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("a.status = $%d", addArg(params.Status)))
	}

	query := applicantSummarySelect() + `
WHERE ` + strings.Join(conditions, " AND ") + `
ORDER BY ` + applicantOrderClause(params.Sort) + `
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list applicants: %w", err)
	}
	defer rows.Close()

	items := make([]domain.ApplicantSummary, 0)
	for rows.Next() {
		item, err := scanApplicantSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applicants: %w", err)
	}

	return items, nil
}

func (r *ApplicationRepository) ListApplicantExportRows(ctx context.Context, params domain.RecruiterApplicantListParams) ([]domain.ApplicantExportRow, error) {
	const query = `
SELECT
	a.id,
	TRIM(cp.first_name || ' ' || cp.last_name) AS candidate_name,
	u.email,
	COALESCE(cp.phone, ''),
	COALESCE(cp.current_title, ''),
	a.stage,
	a.status,
	a.applied_at,
	COALESCE(f.original_name, ''),
	COALESCE(STRING_AGG(DISTINCT cs.name, ', '), '') AS skills,
	v.title
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
JOIN users u ON u.id = a.candidate_user_id
LEFT JOIN files f ON f.id = a.resume_file_id
LEFT JOIN candidate_skills cs ON cs.candidate_user_id = a.candidate_user_id
WHERE a.vacancy_id = $1
  AND v.company_id = $2
GROUP BY a.id, cp.first_name, cp.last_name, u.email, cp.phone, cp.current_title, a.stage, a.status, a.applied_at, f.original_name, v.title
ORDER BY a.applied_at DESC, a.id DESC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, params.VacancyID, params.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("list applicant export rows: %w", err)
	}
	defer rows.Close()

	items := make([]domain.ApplicantExportRow, 0)
	for rows.Next() {
		var item domain.ApplicantExportRow
		var skills string
		if err := rows.Scan(
			&item.ApplicationID,
			&item.CandidateName,
			&item.CandidateEmail,
			&item.CandidatePhone,
			&item.CandidateTitle,
			&item.Stage,
			&item.Status,
			&item.AppliedAt,
			&item.ResumeFilename,
			&skills,
			&item.VacancyTitle,
		); err != nil {
			return nil, fmt.Errorf("scan applicant export row: %w", err)
		}
		if strings.TrimSpace(skills) != "" {
			item.Skills = strings.Split(skills, ", ")
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applicant export rows: %w", err)
	}

	return items, nil
}

func (r *ApplicationRepository) Update(ctx context.Context, application *domain.Application) error {
	const query = `
UPDATE applications
SET resume_file_id = $2,
    cover_letter = $3,
    stage = $4,
    status = $5,
    reviewed_at = $6
WHERE id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		application.ID,
		application.ResumeFileID,
		nullIfEmpty(application.CoverLetter),
		application.Stage,
		application.Status,
		application.ReviewedAt,
	).Scan(&application.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("application not found")
		}
		return fmt.Errorf("update application: %w", err)
	}

	return nil
}

func (r *InterviewRepository) Create(ctx context.Context, interview *domain.Interview) error {
	const query = `
INSERT INTO interviews (
	application_id,
	vacancy_id,
	candidate_user_id,
	recruiter_user_id,
	company_id,
	scheduled_at,
	duration_minutes,
	location,
	meeting_url,
	notes,
	status,
	cancelled_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		interview.ApplicationID,
		interview.VacancyID,
		interview.CandidateUserID,
		interview.RecruiterUserID,
		interview.CompanyID,
		interview.ScheduledAt,
		interview.DurationMinutes,
		nullIfEmpty(interview.Location),
		nullIfEmpty(interview.MeetingURL),
		nullIfEmpty(interview.Notes),
		interview.Status,
		interview.CancelledAt,
	).Scan(&interview.ID, &interview.CreatedAt, &interview.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create interview: %w", err)
	}
	return nil
}

func (r *InterviewRepository) GetByID(ctx context.Context, interviewID uuid.UUID) (*domain.Interview, error) {
	const query = `
SELECT
	id,
	application_id,
	vacancy_id,
	candidate_user_id,
	recruiter_user_id,
	company_id,
	scheduled_at,
	duration_minutes,
	COALESCE(location, ''),
	COALESCE(meeting_url, ''),
	COALESCE(notes, ''),
	status,
	created_at,
	updated_at,
	cancelled_at
FROM interviews
WHERE id = $1;
`

	return scanInterview(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, interviewID))
}

func (r *InterviewRepository) ListByApplicationID(ctx context.Context, applicationID uuid.UUID) ([]domain.Interview, error) {
	const query = `
SELECT
	id,
	application_id,
	vacancy_id,
	candidate_user_id,
	recruiter_user_id,
	company_id,
	scheduled_at,
	duration_minutes,
	COALESCE(location, ''),
	COALESCE(meeting_url, ''),
	COALESCE(notes, ''),
	status,
	created_at,
	updated_at,
	cancelled_at
FROM interviews
WHERE application_id = $1
ORDER BY scheduled_at DESC, created_at DESC;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, applicationID)
	if err != nil {
		return nil, fmt.Errorf("list interviews by application: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Interview, 0)
	for rows.Next() {
		item, err := scanInterview(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate interviews: %w", err)
	}
	return items, nil
}

func (r *InterviewRepository) Update(ctx context.Context, interview *domain.Interview) error {
	const query = `
UPDATE interviews
SET scheduled_at = $2,
    duration_minutes = $3,
    location = $4,
    meeting_url = $5,
    notes = $6,
    status = $7,
    cancelled_at = $8
WHERE id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		interview.ID,
		interview.ScheduledAt,
		interview.DurationMinutes,
		nullIfEmpty(interview.Location),
		nullIfEmpty(interview.MeetingURL),
		nullIfEmpty(interview.Notes),
		interview.Status,
		interview.CancelledAt,
	).Scan(&interview.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("interview not found")
		}
		return fmt.Errorf("update interview: %w", err)
	}
	return nil
}

func applicationDetailSelect() string {
	return `
SELECT
	a.id,
	a.vacancy_id,
	a.candidate_user_id,
	a.resume_file_id,
	COALESCE(a.cover_letter, ''),
	a.stage,
	a.status,
	a.applied_at,
	a.reviewed_at,
	a.updated_at,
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
	COALESCE(c.country, ''),
	cp.user_id,
	u.email,
	cp.first_name,
	cp.last_name,
	COALESCE(cp.current_title, ''),
	COALESCE(cp.phone, ''),
	COALESCE(cp.city, ''),
	COALESCE(cp.country, ''),
	f.id,
	f.owner_user_id,
	COALESCE(f.original_name, ''),
	COALESCE(f.stored_name, ''),
	COALESCE(f.storage_path, ''),
	COALESCE(f.mime_type, ''),
	f.size_bytes,
	COALESCE(f.purpose, ''),
	f.created_at
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN companies c ON c.id = v.company_id
JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
JOIN users u ON u.id = a.candidate_user_id
LEFT JOIN files f ON f.id = a.resume_file_id
`
}

func candidateApplicationSummarySelect() string {
	return `
SELECT
	a.id,
	a.vacancy_id,
	a.candidate_user_id,
	a.resume_file_id,
	COALESCE(a.cover_letter, ''),
	a.stage,
	a.status,
	a.applied_at,
	a.reviewed_at,
	a.updated_at,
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
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN companies c ON c.id = v.company_id
`
}

func applicantSummarySelect() string {
	return `
SELECT
	a.id,
	a.vacancy_id,
	a.candidate_user_id,
	a.resume_file_id,
	COALESCE(a.cover_letter, ''),
	a.stage,
	a.status,
	a.applied_at,
	a.reviewed_at,
	a.updated_at,
	cp.user_id,
	cp.first_name,
	cp.last_name,
	COALESCE(cp.current_title, ''),
	COALESCE(cp.city, ''),
	COALESCE(cp.country, '')
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
JOIN users u ON u.id = a.candidate_user_id
`
}

func applicantOrderClause(sort string) string {
	if sort == "oldest" {
		return "a.applied_at ASC, a.id ASC"
	}

	return "a.applied_at DESC, a.id DESC"
}

func scanApplicationDetail(scanner rowScanner) (*domain.ApplicationDetail, error) {
	var (
		detail          domain.ApplicationDetail
		resumeID        pgtype.UUID
		reviewedAt      pgtype.Timestamptz
		salaryMin       pgtype.Int4
		salaryMax       pgtype.Int4
		published       pgtype.Timestamptz
		fileID          pgtype.UUID
		fileOwnerUserID pgtype.UUID
		fileSize        pgtype.Int8
		fileCreatedAt   pgtype.Timestamptz
		file            domain.File
	)

	err := scanner.Scan(
		&detail.Application.ID,
		&detail.Application.VacancyID,
		&detail.Application.CandidateUserID,
		&resumeID,
		&detail.Application.CoverLetter,
		&detail.Application.Stage,
		&detail.Application.Status,
		&detail.Application.AppliedAt,
		&reviewedAt,
		&detail.Application.UpdatedAt,
		&detail.Vacancy.ID,
		&detail.Vacancy.Title,
		&detail.Vacancy.Slug,
		&detail.Vacancy.Department,
		&detail.Vacancy.EmploymentType,
		&detail.Vacancy.WorkplaceType,
		&detail.Vacancy.SeniorityLevel,
		&detail.Vacancy.City,
		&detail.Vacancy.Country,
		&salaryMin,
		&salaryMax,
		&detail.Vacancy.SalaryCurrency,
		&detail.Vacancy.Status,
		&detail.Vacancy.CreatedAt,
		&published,
		&detail.Vacancy.UpdatedAt,
		&detail.Vacancy.Company.ID,
		&detail.Vacancy.Company.Name,
		&detail.Vacancy.Company.Slug,
		&detail.Vacancy.Company.City,
		&detail.Vacancy.Company.Country,
		&detail.Candidate.UserID,
		&detail.Candidate.Email,
		&detail.Candidate.FirstName,
		&detail.Candidate.LastName,
		&detail.Candidate.CurrentTitle,
		&detail.Candidate.Phone,
		&detail.Candidate.City,
		&detail.Candidate.Country,
		&fileID,
		&fileOwnerUserID,
		&file.OriginalName,
		&file.StoredName,
		&file.StoragePath,
		&file.MimeType,
		&fileSize,
		&file.Purpose,
		&fileCreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("application not found")
		}
		return nil, fmt.Errorf("scan application detail: %w", err)
	}

	detail.Application.ResumeFileID = uuidPtrFromPGUUID(resumeID)
	detail.Application.ReviewedAt = timePtrFromTimestamptz(reviewedAt)
	detail.Vacancy.SalaryMin = intPtrFromInt4(salaryMin)
	detail.Vacancy.SalaryMax = intPtrFromInt4(salaryMax)
	detail.Vacancy.PublishedAt = timePtrFromTimestamptz(published)
	if fileID.Valid {
		detail.ResumeFile = &file
		if id := uuidPtrFromPGUUID(fileID); id != nil {
			detail.ResumeFile.ID = *id
		}
		if ownerID := uuidPtrFromPGUUID(fileOwnerUserID); ownerID != nil {
			detail.ResumeFile.OwnerUserID = *ownerID
		}
		if fileSize.Valid {
			detail.ResumeFile.SizeBytes = fileSize.Int64
		}
		if fileCreatedAt.Valid {
			detail.ResumeFile.CreatedAt = fileCreatedAt.Time
		}
	}

	return &detail, nil
}

func scanCandidateApplicationSummary(scanner rowScanner) (*domain.CandidateApplicationSummary, error) {
	var (
		item       domain.CandidateApplicationSummary
		resumeID   pgtype.UUID
		reviewedAt pgtype.Timestamptz
		salaryMin  pgtype.Int4
		salaryMax  pgtype.Int4
		published  pgtype.Timestamptz
	)

	err := scanner.Scan(
		&item.Application.ID,
		&item.Application.VacancyID,
		&item.Application.CandidateUserID,
		&resumeID,
		&item.Application.CoverLetter,
		&item.Application.Stage,
		&item.Application.Status,
		&item.Application.AppliedAt,
		&reviewedAt,
		&item.Application.UpdatedAt,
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
		&published,
		&item.Vacancy.UpdatedAt,
		&item.Vacancy.Company.ID,
		&item.Vacancy.Company.Name,
		&item.Vacancy.Company.Slug,
		&item.Vacancy.Company.City,
		&item.Vacancy.Company.Country,
	)
	if err != nil {
		return nil, fmt.Errorf("scan candidate application summary: %w", err)
	}

	item.Application.ResumeFileID = uuidPtrFromPGUUID(resumeID)
	item.Application.ReviewedAt = timePtrFromTimestamptz(reviewedAt)
	item.Vacancy.SalaryMin = intPtrFromInt4(salaryMin)
	item.Vacancy.SalaryMax = intPtrFromInt4(salaryMax)
	item.Vacancy.PublishedAt = timePtrFromTimestamptz(published)

	return &item, nil
}

func scanApplicantSummary(scanner rowScanner) (*domain.ApplicantSummary, error) {
	var (
		item       domain.ApplicantSummary
		resumeID   pgtype.UUID
		reviewedAt pgtype.Timestamptz
	)

	err := scanner.Scan(
		&item.Application.ID,
		&item.Application.VacancyID,
		&item.Application.CandidateUserID,
		&resumeID,
		&item.Application.CoverLetter,
		&item.Application.Stage,
		&item.Application.Status,
		&item.Application.AppliedAt,
		&reviewedAt,
		&item.Application.UpdatedAt,
		&item.Candidate.UserID,
		&item.Candidate.FirstName,
		&item.Candidate.LastName,
		&item.Candidate.CurrentTitle,
		&item.Candidate.City,
		&item.Candidate.Country,
	)
	if err != nil {
		return nil, fmt.Errorf("scan applicant summary: %w", err)
	}

	item.Application.ResumeFileID = uuidPtrFromPGUUID(resumeID)
	item.Application.ReviewedAt = timePtrFromTimestamptz(reviewedAt)
	item.HasResume = item.Application.ResumeFileID != nil

	return &item, nil
}

func scanInterview(scanner rowScanner) (*domain.Interview, error) {
	var interview domain.Interview
	var cancelledAt pgtype.Timestamptz

	if err := scanner.Scan(
		&interview.ID,
		&interview.ApplicationID,
		&interview.VacancyID,
		&interview.CandidateUserID,
		&interview.RecruiterUserID,
		&interview.CompanyID,
		&interview.ScheduledAt,
		&interview.DurationMinutes,
		&interview.Location,
		&interview.MeetingURL,
		&interview.Notes,
		&interview.Status,
		&interview.CreatedAt,
		&interview.UpdatedAt,
		&cancelledAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("interview not found")
		}
		return nil, fmt.Errorf("scan interview: %w", err)
	}

	interview.CancelledAt = timePtrFromTimestamptz(cancelledAt)
	return &interview, nil
}

func uuidPtrFromPGUUID(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}

	id, err := uuid.FromBytes(value.Bytes[:])
	if err != nil {
		return nil
	}

	return &id
}
