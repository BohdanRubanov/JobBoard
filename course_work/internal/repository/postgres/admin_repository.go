package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type AdminRepository struct {
	pool *pgxpool.Pool
}

func NewAdminRepository(pool *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{pool: pool}
}

func (r *AdminRepository) GetOverview(ctx context.Context) (*domain.AdminOverview, error) {
	const query = `
SELECT
    (SELECT COUNT(*)::INT FROM users) AS total_users,
    (SELECT COUNT(*)::INT FROM users WHERE role = 'candidate') AS total_candidates,
    (SELECT COUNT(*)::INT FROM users WHERE role = 'recruiter') AS total_recruiters,
    (SELECT COUNT(*)::INT FROM companies WHERE status = 'active') AS total_companies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'published') AS published_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'draft') AS draft_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'archived') AS archived_vacancies,
    (SELECT COUNT(*)::INT FROM applications) AS total_applications,
    (SELECT COUNT(*)::INT FROM users WHERE created_at >= NOW() - INTERVAL '7 days') AS new_users_week,
    (SELECT COUNT(*)::INT FROM applications WHERE applied_at >= NOW() - INTERVAL '7 days') AS new_apps_week;
`
	var ov domain.AdminOverview
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query).Scan(
		&ov.TotalUsers,
		&ov.TotalCandidates,
		&ov.TotalRecruiters,
		&ov.TotalCompanies,
		&ov.PublishedVacancies,
		&ov.DraftVacancies,
		&ov.ArchivedVacancies,
		&ov.TotalApplications,
		&ov.NewUsersThisWeek,
		&ov.NewAppsThisWeek,
	)
	if err != nil {
		return nil, fmt.Errorf("get admin overview: %w", err)
	}
	return &ov, nil
}

func (r *AdminRepository) ListUsers(ctx context.Context, params domain.AdminListParams) ([]domain.AdminUserSummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"1=1"}
	if q := strings.TrimSpace(params.Query); q != "" {
		patIdx := addArg("%" + q + "%")
		conditions = append(conditions, fmt.Sprintf("u.email ILIKE $%d", patIdx))
	}
	if params.Role != "" {
		conditions = append(conditions, fmt.Sprintf("u.role = $%d", addArg(params.Role)))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("u.status = $%d", addArg(params.Status)))
	}

	countQuery := `SELECT COUNT(*)::INT FROM users u WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin users: %w", err)
	}

	query := fmt.Sprintf(`
SELECT u.id, u.email, u.role, u.status, u.last_login_at, u.created_at
FROM users u
WHERE %s
ORDER BY u.created_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin users: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminUserSummary, 0)
	for rows.Next() {
		var u domain.AdminUserSummary
		var lastLogin pgtype.Timestamptz
		if err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.Status, &lastLogin, &u.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan admin user: %w", err)
		}
		u.LastLoginAt = timestamptzPtr(lastLogin)
		items = append(items, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin users: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) GetUserDetail(ctx context.Context, userID uuid.UUID) (*domain.AdminUserDetail, error) {
	const query = `
SELECT
    u.id, u.email, u.role, u.status,
    COALESCE(u.avatar_url, ''),
    u.email_verified_at, u.last_login_at, u.created_at, u.updated_at,
    (SELECT COUNT(*)::INT FROM sessions s WHERE s.user_id = u.id AND s.revoked_at IS NULL AND s.expires_at > NOW()) AS sessions_count,
    CASE u.role
        WHEN 'candidate' THEN COALESCE((SELECT cp.first_name FROM candidate_profiles cp WHERE cp.user_id = u.id), '')
        WHEN 'recruiter' THEN COALESCE((SELECT rp.first_name FROM recruiter_profiles rp WHERE rp.user_id = u.id), '')
        ELSE ''
    END AS first_name,
    CASE u.role
        WHEN 'candidate' THEN COALESCE((SELECT cp.last_name FROM candidate_profiles cp WHERE cp.user_id = u.id), '')
        WHEN 'recruiter' THEN COALESCE((SELECT rp.last_name FROM recruiter_profiles rp WHERE rp.user_id = u.id), '')
        ELSE ''
    END AS last_name,
    CASE u.role
        WHEN 'candidate' THEN COALESCE((SELECT cp.current_title FROM candidate_profiles cp WHERE cp.user_id = u.id), '')
        WHEN 'recruiter' THEN COALESCE((SELECT rp.job_title FROM recruiter_profiles rp WHERE rp.user_id = u.id), '')
        ELSE ''
    END AS title
FROM users u
WHERE u.id = $1;
`
	var d domain.AdminUserDetail
	var emailVerifiedAt, lastLoginAt pgtype.Timestamptz
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID).Scan(
		&d.ID, &d.Email, &d.Role, &d.Status,
		&d.AvatarURL,
		&emailVerifiedAt, &lastLoginAt, &d.CreatedAt, &d.UpdatedAt,
		&d.SessionsCount,
		&d.FirstName, &d.LastName, &d.Title,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("користувача не знайдено")
		}
		return nil, fmt.Errorf("get admin user detail: %w", err)
	}
	d.EmailVerifiedAt = timestamptzPtr(emailVerifiedAt)
	d.LastLoginAt = timestamptzPtr(lastLoginAt)
	return &d, nil
}

func (r *AdminRepository) BlockUser(ctx context.Context, userID uuid.UUID) error {
	const query = `UPDATE users SET status = 'suspended' WHERE id = $1 AND status != 'suspended';`
	_, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("block user: %w", err)
	}
	return nil
}

func (r *AdminRepository) UnblockUser(ctx context.Context, userID uuid.UUID) error {
	const query = `UPDATE users SET status = 'active' WHERE id = $1 AND status = 'suspended';`
	_, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("unblock user: %w", err)
	}
	return nil
}

func (r *AdminRepository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	const query = `DELETE FROM users WHERE id = $1;`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("користувача не знайдено")
	}
	return nil
}

func (r *AdminRepository) ListCandidates(ctx context.Context, params domain.AdminListParams) ([]domain.AdminCandidateSummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"u.role = 'candidate'"}
	if q := strings.TrimSpace(params.Query); q != "" {
		patIdx := addArg("%" + q + "%")
		conditions = append(conditions, fmt.Sprintf(
			"(u.email ILIKE $%[1]d OR COALESCE(cp.first_name,'') ILIKE $%[1]d OR COALESCE(cp.last_name,'') ILIKE $%[1]d)",
			patIdx,
		))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("u.status = $%d", addArg(params.Status)))
	}

	countQuery := `
SELECT COUNT(*)::INT FROM users u
LEFT JOIN candidate_profiles cp ON cp.user_id = u.id
WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin candidates: %w", err)
	}

	query := fmt.Sprintf(`
SELECT
    u.id, u.email, u.status, u.created_at,
    COALESCE(cp.first_name, ''), COALESCE(cp.last_name, ''),
    COALESCE(cp.current_title, ''), COALESCE(cp.city, ''), COALESCE(cp.country, ''),
    (SELECT COUNT(*)::INT FROM candidate_skills cs WHERE cs.candidate_user_id = u.id),
    (SELECT COUNT(*)::INT FROM applications a WHERE a.candidate_user_id = u.id),
    (cp.resume_file_id IS NOT NULL)
FROM users u
LEFT JOIN candidate_profiles cp ON cp.user_id = u.id
WHERE %s
ORDER BY u.created_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin candidates: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminCandidateSummary, 0)
	for rows.Next() {
		var c domain.AdminCandidateSummary
		if err := rows.Scan(
			&c.UserID, &c.Email, &c.Status, &c.CreatedAt,
			&c.FirstName, &c.LastName,
			&c.CurrentTitle, &c.City, &c.Country,
			&c.SkillsCount, &c.ApplicationsCount, &c.HasResume,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin candidate: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin candidates: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) ListRecruiters(ctx context.Context, params domain.AdminListParams) ([]domain.AdminRecruiterSummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"u.role = 'recruiter'"}
	if q := strings.TrimSpace(params.Query); q != "" {
		patIdx := addArg("%" + q + "%")
		conditions = append(conditions, fmt.Sprintf(
			"(u.email ILIKE $%[1]d OR COALESCE(rp.first_name,'') ILIKE $%[1]d OR COALESCE(rp.last_name,'') ILIKE $%[1]d OR COALESCE(co.name,'') ILIKE $%[1]d)",
			patIdx,
		))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("u.status = $%d", addArg(params.Status)))
	}

	countQuery := `
SELECT COUNT(*)::INT FROM users u
LEFT JOIN recruiter_profiles rp ON rp.user_id = u.id
LEFT JOIN companies co ON co.id = rp.company_id
WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin recruiters: %w", err)
	}

	query := fmt.Sprintf(`
SELECT
    u.id, u.email, u.status, u.created_at,
    COALESCE(rp.first_name, ''), COALESCE(rp.last_name, ''),
    rp.company_id,
    COALESCE(co.name, ''),
    (SELECT COUNT(*)::INT FROM vacancies v WHERE v.created_by_user_id = u.id),
    (SELECT COUNT(*)::INT FROM applications a
     JOIN vacancies v2 ON v2.id = a.vacancy_id
     WHERE v2.created_by_user_id = u.id)
FROM users u
LEFT JOIN recruiter_profiles rp ON rp.user_id = u.id
LEFT JOIN companies co ON co.id = rp.company_id
WHERE %s
ORDER BY u.created_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin recruiters: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminRecruiterSummary, 0)
	for rows.Next() {
		var rec domain.AdminRecruiterSummary
		var companyID pgtype.UUID
		if err := rows.Scan(
			&rec.UserID, &rec.Email, &rec.Status, &rec.CreatedAt,
			&rec.FirstName, &rec.LastName,
			&companyID,
			&rec.CompanyName,
			&rec.VacanciesCount, &rec.ApplicationsCount,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin recruiter: %w", err)
		}
		if companyID.Valid {
			id := uuid.UUID(companyID.Bytes)
			rec.CompanyID = &id
		}
		items = append(items, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin recruiters: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) ListCompanies(ctx context.Context, params domain.AdminListParams) ([]domain.AdminCompanySummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"c.status != 'deleted'"}
	if q := strings.TrimSpace(params.Query); q != "" {
		patIdx := addArg("%" + q + "%")
		conditions = append(conditions, fmt.Sprintf(
			"(c.name ILIKE $%[1]d OR COALESCE(c.industry,'') ILIKE $%[1]d OR COALESCE(c.city,'') ILIKE $%[1]d)",
			patIdx,
		))
	}

	countQuery := `SELECT COUNT(*)::INT FROM companies c WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin companies: %w", err)
	}

	query := fmt.Sprintf(`
SELECT
    c.id, c.name, c.slug,
    COALESCE(c.logo_url, ''),
    COALESCE(c.industry, ''), COALESCE(c.city, ''), COALESCE(c.country, ''), COALESCE(c.size_range, ''),
    c.status,
    (SELECT COUNT(*)::INT FROM vacancies v WHERE v.company_id = c.id AND v.status = 'published'),
    (SELECT COUNT(*)::INT FROM recruiter_profiles rp WHERE rp.company_id = c.id),
    c.created_at
FROM companies c
WHERE %s
ORDER BY c.created_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin companies: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminCompanySummary, 0)
	for rows.Next() {
		var co domain.AdminCompanySummary
		if err := rows.Scan(
			&co.ID, &co.Name, &co.Slug,
			&co.LogoURL,
			&co.Industry, &co.City, &co.Country, &co.SizeRange,
			&co.Status,
			&co.VacanciesCount, &co.RecruitersCount,
			&co.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin company: %w", err)
		}
		items = append(items, co)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin companies: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) GetCompanyDetail(ctx context.Context, companyID uuid.UUID) (*domain.AdminCompanyDetail, error) {
	const query = `
SELECT
    c.id, c.name, c.slug,
    COALESCE(c.logo_url, ''),
    COALESCE(c.description, ''), COALESCE(c.website_url, ''), COALESCE(c.industry, ''),
    COALESCE(c.city, ''), COALESCE(c.country, ''), COALESCE(c.size_range, ''),
    c.status,
    (SELECT COUNT(*)::INT FROM vacancies v WHERE v.company_id = c.id),
    (SELECT COUNT(*)::INT FROM recruiter_profiles rp WHERE rp.company_id = c.id),
    c.created_at, c.updated_at
FROM companies c
WHERE c.id = $1;
`
	var co domain.AdminCompanyDetail
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, companyID).Scan(
		&co.ID, &co.Name, &co.Slug,
		&co.LogoURL,
		&co.Description, &co.WebsiteURL, &co.Industry,
		&co.City, &co.Country, &co.SizeRange,
		&co.Status,
		&co.VacanciesCount, &co.RecruitersCount,
		&co.CreatedAt, &co.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("компанію не знайдено")
		}
		return nil, fmt.Errorf("get admin company detail: %w", err)
	}
	return &co, nil
}

func (r *AdminRepository) DeleteCompany(ctx context.Context, companyID uuid.UUID) error {
	const query = `UPDATE companies SET status = 'deleted' WHERE id = $1 AND status != 'deleted';`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, companyID)
	if err != nil {
		return fmt.Errorf("delete company: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("компанію не знайдено")
	}
	return nil
}

func (r *AdminRepository) ListVacancies(ctx context.Context, params domain.AdminVacancyListParams) ([]domain.AdminVacancySummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"1=1"}
	if q := strings.TrimSpace(params.Query); q != "" {
		patIdx := addArg("%" + q + "%")
		conditions = append(conditions, fmt.Sprintf("(v.title ILIKE $%[1]d OR c.name ILIKE $%[1]d)", patIdx))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("v.status = $%d", addArg(params.Status)))
	}
	if params.CompanyID != "" {
		conditions = append(conditions, fmt.Sprintf("v.company_id = $%d", addArg(params.CompanyID)))
	}
	if params.EmploymentType != "" {
		conditions = append(conditions, fmt.Sprintf("v.employment_type = $%d", addArg(params.EmploymentType)))
	}
	if params.WorkplaceType != "" {
		conditions = append(conditions, fmt.Sprintf("v.workplace_type = $%d", addArg(params.WorkplaceType)))
	}
	if params.SeniorityLevel != "" {
		conditions = append(conditions, fmt.Sprintf("v.seniority_level = $%d", addArg(params.SeniorityLevel)))
	}

	countQuery := `
SELECT COUNT(*)::INT FROM vacancies v
JOIN companies c ON c.id = v.company_id
WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin vacancies: %w", err)
	}

	query := fmt.Sprintf(`
SELECT
    v.id, v.title, v.company_id, c.name,
    COALESCE(c.logo_url, ''),
    v.status, COALESCE(v.employment_type,''), COALESCE(v.workplace_type,''), COALESCE(v.seniority_level,''),
    COALESCE(v.city,''), COALESCE(v.country,''),
    v.salary_min, v.salary_max, COALESCE(v.salary_currency,''),
    (SELECT COUNT(*)::INT FROM applications a WHERE a.vacancy_id = v.id),
    v.created_at, v.published_at
FROM vacancies v
JOIN companies c ON c.id = v.company_id
WHERE %s
ORDER BY v.created_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin vacancies: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminVacancySummary, 0)
	for rows.Next() {
		var v domain.AdminVacancySummary
		var publishedAt pgtype.Timestamptz
		if err := rows.Scan(
			&v.ID, &v.Title, &v.CompanyID, &v.CompanyName,
			&v.CompanyLogoURL,
			&v.Status, &v.EmploymentType, &v.WorkplaceType, &v.SeniorityLevel,
			&v.City, &v.Country,
			&v.SalaryMin, &v.SalaryMax, &v.SalaryCurrency,
			&v.ApplicationsCount,
			&v.CreatedAt, &publishedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin vacancy: %w", err)
		}
		v.PublishedAt = timestamptzPtr(publishedAt)
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin vacancies: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) PublishVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	now := time.Now()
	const query = `UPDATE vacancies SET status = 'published', published_at = $2 WHERE id = $1 AND status != 'published';`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, vacancyID, now)
	if err != nil {
		return fmt.Errorf("admin publish vacancy: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("vacancy not found or already published")
	}
	return nil
}

func (r *AdminRepository) ArchiveVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	const query = `UPDATE vacancies SET status = 'archived' WHERE id = $1 AND status != 'archived';`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, vacancyID)
	if err != nil {
		return fmt.Errorf("admin archive vacancy: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("vacancy not found or already archived")
	}
	return nil
}

func (r *AdminRepository) UnpublishVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	const query = `UPDATE vacancies SET status = 'closed', closed_at = NOW() WHERE id = $1 AND status = 'published';`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, vacancyID)
	if err != nil {
		return fmt.Errorf("admin unpublish vacancy: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("vacancy not found or not published")
	}
	return nil
}

func (r *AdminRepository) DeleteVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	const query = `DELETE FROM vacancies WHERE id = $1;`
	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, vacancyID)
	if err != nil {
		return fmt.Errorf("admin delete vacancy: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("вакансію не знайдено")
	}
	return nil
}

func (r *AdminRepository) ListApplications(ctx context.Context, params domain.AdminApplicationListParams) ([]domain.AdminApplicationSummary, int, error) {
	limit := normalizeAdminLimit(params.Limit)
	offset := normalizeAdminOffset(params.Offset)

	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conditions := []string{"1=1"}
	if params.VacancyID != "" {
		conditions = append(conditions, fmt.Sprintf("a.vacancy_id = $%d", addArg(params.VacancyID)))
	}
	if params.CompanyID != "" {
		conditions = append(conditions, fmt.Sprintf("v.company_id = $%d", addArg(params.CompanyID)))
	}
	if params.CandidateID != "" {
		conditions = append(conditions, fmt.Sprintf("a.candidate_user_id = $%d", addArg(params.CandidateID)))
	}
	if params.Stage != "" {
		conditions = append(conditions, fmt.Sprintf("a.stage = $%d", addArg(params.Stage)))
	}
	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("a.status = $%d", addArg(params.Status)))
	}

	countQuery := `
SELECT COUNT(*)::INT FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN companies co ON co.id = v.company_id
JOIN users u ON u.id = a.candidate_user_id
WHERE ` + strings.Join(conditions, " AND ")
	var total int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin applications: %w", err)
	}

	query := fmt.Sprintf(`
SELECT
    a.id, a.vacancy_id, v.title, v.company_id, co.name,
    COALESCE(co.logo_url, ''),
    a.candidate_user_id, u.email,
    COALESCE((SELECT cp.first_name || ' ' || cp.last_name FROM candidate_profiles cp WHERE cp.user_id = a.candidate_user_id), u.email),
    a.stage, a.status, a.applied_at, a.updated_at
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN companies co ON co.id = v.company_id
JOIN users u ON u.id = a.candidate_user_id
WHERE %s
ORDER BY a.applied_at DESC
LIMIT $%d OFFSET $%d;`,
		strings.Join(conditions, " AND "),
		addArg(limit),
		addArg(offset),
	)

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin applications: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AdminApplicationSummary, 0)
	for rows.Next() {
		var app domain.AdminApplicationSummary
		if err := rows.Scan(
			&app.ID, &app.VacancyID, &app.VacancyTitle, &app.CompanyID, &app.CompanyName,
			&app.CompanyLogoURL,
			&app.CandidateUserID, &app.CandidateEmail, &app.CandidateName,
			&app.Stage, &app.Status, &app.AppliedAt, &app.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin application: %w", err)
		}
		items = append(items, app)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin applications: %w", err)
	}
	return items, total, nil
}

func (r *AdminRepository) GetApplicationDetail(ctx context.Context, appID uuid.UUID) (*domain.AdminApplicationDetail, error) {
	const query = `
SELECT
    a.id, a.vacancy_id, v.title, v.company_id, co.name,
    COALESCE(co.logo_url, ''),
    a.candidate_user_id, u.email,
    COALESCE((SELECT cp.first_name || ' ' || cp.last_name FROM candidate_profiles cp WHERE cp.user_id = a.candidate_user_id), u.email),
    COALESCE(a.cover_letter, ''),
    a.stage, a.status, a.applied_at, a.reviewed_at, a.updated_at
FROM applications a
JOIN vacancies v ON v.id = a.vacancy_id
JOIN companies co ON co.id = v.company_id
JOIN users u ON u.id = a.candidate_user_id
WHERE a.id = $1;
`
	var app domain.AdminApplicationDetail
	var reviewedAt pgtype.Timestamptz
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, appID).Scan(
		&app.ID, &app.VacancyID, &app.VacancyTitle, &app.CompanyID, &app.CompanyName,
		&app.CompanyLogoURL,
		&app.CandidateUserID, &app.CandidateEmail, &app.CandidateName,
		&app.CoverLetter,
		&app.Stage, &app.Status, &app.AppliedAt, &reviewedAt, &app.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("заявку не знайдено")
		}
		return nil, fmt.Errorf("get admin application detail: %w", err)
	}
	app.ReviewedAt = timestamptzPtr(reviewedAt)
	return &app, nil
}

func (r *AdminRepository) GetAnalytics(ctx context.Context) (*domain.AdminAnalytics, error) {
	const overviewQuery = `
SELECT
    (SELECT COUNT(*)::INT FROM users) AS total_users,
    (SELECT COUNT(*)::INT FROM users WHERE role = 'candidate') AS total_candidates,
    (SELECT COUNT(*)::INT FROM users WHERE role = 'recruiter') AS total_recruiters,
    (SELECT COUNT(*)::INT FROM companies WHERE status = 'active') AS total_companies,
    (SELECT COUNT(*)::INT FROM vacancies) AS total_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'published') AS published_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'draft') AS draft_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'archived') AS archived_vacancies,
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'closed') AS closed_vacancies,
    (SELECT COUNT(*)::INT FROM applications) AS total_applications;
`
	var a domain.AdminAnalytics
	err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, overviewQuery).Scan(
		&a.TotalUsers, &a.TotalCandidates, &a.TotalRecruiters, &a.TotalCompanies,
		&a.TotalVacancies, &a.PublishedVacancies, &a.DraftVacancies,
		&a.ArchivedVacancies, &a.ClosedVacancies, &a.TotalApplications,
	)
	if err != nil {
		return nil, fmt.Errorf("get analytics overview: %w", err)
	}

	const stageQuery = `
SELECT stage, COUNT(*)::INT FROM applications GROUP BY stage;
`
	stageRows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, stageQuery)
	if err != nil {
		return nil, fmt.Errorf("get analytics stages: %w", err)
	}
	defer stageRows.Close()
	a.AppsByStage = make(map[string]int)
	for stageRows.Next() {
		var stage string
		var cnt int
		if err := stageRows.Scan(&stage, &cnt); err != nil {
			return nil, fmt.Errorf("scan analytics stage: %w", err)
		}
		a.AppsByStage[stage] = cnt
	}
	_ = stageRows.Err()

	const topCompaniesQuery = `
SELECT c.id, c.name, COUNT(v.id)::INT AS vacancy_count
FROM companies c
LEFT JOIN vacancies v ON v.company_id = c.id AND v.status = 'published'
WHERE c.status = 'active'
GROUP BY c.id, c.name
ORDER BY vacancy_count DESC
LIMIT 10;
`
	compRows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, topCompaniesQuery)
	if err != nil {
		return nil, fmt.Errorf("get analytics top companies: %w", err)
	}
	defer compRows.Close()
	a.TopCompaniesByVacancies = make([]domain.AdminTopCompany, 0)
	for compRows.Next() {
		var tc domain.AdminTopCompany
		if err := compRows.Scan(&tc.ID, &tc.Name, &tc.VacancyCount); err != nil {
			return nil, fmt.Errorf("scan top company: %w", err)
		}
		a.TopCompaniesByVacancies = append(a.TopCompaniesByVacancies, tc)
	}
	_ = compRows.Err()

	const dailyUsersQuery = `
SELECT DATE(created_at)::TEXT, COUNT(*)::INT
FROM users
WHERE created_at >= NOW() - INTERVAL '7 days'
GROUP BY DATE(created_at)
ORDER BY DATE(created_at) ASC;
`
	userDayRows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, dailyUsersQuery)
	if err != nil {
		return nil, fmt.Errorf("get analytics daily users: %w", err)
	}
	defer userDayRows.Close()
	a.NewUsersLast7Days = make([]domain.AdminDailyCount, 0)
	for userDayRows.Next() {
		var dc domain.AdminDailyCount
		if err := userDayRows.Scan(&dc.Date, &dc.Count); err != nil {
			return nil, fmt.Errorf("scan daily users: %w", err)
		}
		a.NewUsersLast7Days = append(a.NewUsersLast7Days, dc)
	}
	_ = userDayRows.Err()

	const dailyVacanciesQuery = `
SELECT DATE(created_at)::TEXT, COUNT(*)::INT
FROM vacancies
WHERE created_at >= NOW() - INTERVAL '7 days'
GROUP BY DATE(created_at)
ORDER BY DATE(created_at) ASC;
`
	vacDayRows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, dailyVacanciesQuery)
	if err != nil {
		return nil, fmt.Errorf("get analytics daily vacancies: %w", err)
	}
	defer vacDayRows.Close()
	a.NewVacanciesLast7Days = make([]domain.AdminDailyCount, 0)
	for vacDayRows.Next() {
		var dc domain.AdminDailyCount
		if err := vacDayRows.Scan(&dc.Date, &dc.Count); err != nil {
			return nil, fmt.Errorf("scan daily vacancies: %w", err)
		}
		a.NewVacanciesLast7Days = append(a.NewVacanciesLast7Days, dc)
	}
	_ = vacDayRows.Err()

	return &a, nil
}

func normalizeAdminLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func normalizeAdminOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
