package postgres

import (
	"context"
	"errors"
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

type VacancyRepository struct {
	pool *pgxpool.Pool
}

func NewVacancyRepository(pool *pgxpool.Pool) *VacancyRepository {
	return &VacancyRepository{pool: pool}
}

func (r *VacancyRepository) Create(ctx context.Context, vacancy *domain.Vacancy) error {
	const query = `
INSERT INTO vacancies (
	company_id,
	created_by_user_id,
	title,
	slug,
	department,
	employment_type,
	workplace_type,
	seniority_level,
	city,
	country,
	salary_min,
	salary_max,
	salary_currency,
	description,
	requirements,
	benefits,
	status,
	published_at,
	closed_at
) VALUES (
	$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
	$11, $12, $13, $14, $15, $16, $17, $18, $19
)
RETURNING id, created_at, updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		vacancy.CompanyID,
		vacancy.CreatedByUserID,
		vacancy.Title,
		vacancy.Slug,
		nullIfEmpty(vacancy.Department),
		nullIfEmpty(vacancy.EmploymentType),
		nullIfEmpty(vacancy.WorkplaceType),
		nullIfEmpty(vacancy.SeniorityLevel),
		nullIfEmpty(vacancy.City),
		nullIfEmpty(vacancy.Country),
		vacancy.SalaryMin,
		vacancy.SalaryMax,
		nullIfEmpty(vacancy.SalaryCurrency),
		nullIfEmpty(vacancy.Description),
		nullIfEmpty(vacancy.Requirements),
		nullIfEmpty(vacancy.Benefits),
		vacancy.Status,
		vacancy.PublishedAt,
		vacancy.ClosedAt,
	).Scan(&vacancy.ID, &vacancy.CreatedAt, &vacancy.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "vacancies_slug_key") {
			return apperrors.Conflict("vacancy slug is already taken")
		}

		return fmt.Errorf("create vacancy: %w", err)
	}

	return nil
}

func (r *VacancyRepository) Update(ctx context.Context, vacancy *domain.Vacancy) error {
	const query = `
UPDATE vacancies
SET title = $2,
    department = $3,
    employment_type = $4,
    workplace_type = $5,
    seniority_level = $6,
    city = $7,
    country = $8,
    salary_min = $9,
    salary_max = $10,
    salary_currency = $11,
    description = $12,
    requirements = $13,
    benefits = $14,
    status = $15,
    published_at = $16,
    closed_at = $17
WHERE id = $1
RETURNING updated_at;
`

	err := db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		vacancy.ID,
		vacancy.Title,
		nullIfEmpty(vacancy.Department),
		nullIfEmpty(vacancy.EmploymentType),
		nullIfEmpty(vacancy.WorkplaceType),
		nullIfEmpty(vacancy.SeniorityLevel),
		nullIfEmpty(vacancy.City),
		nullIfEmpty(vacancy.Country),
		vacancy.SalaryMin,
		vacancy.SalaryMax,
		nullIfEmpty(vacancy.SalaryCurrency),
		nullIfEmpty(vacancy.Description),
		nullIfEmpty(vacancy.Requirements),
		nullIfEmpty(vacancy.Benefits),
		vacancy.Status,
		vacancy.PublishedAt,
		vacancy.ClosedAt,
	).Scan(&vacancy.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("vacancy not found")
		}

		return fmt.Errorf("update vacancy: %w", err)
	}

	return nil
}

func (r *VacancyRepository) GetByIDAndCompanyID(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID) (*domain.VacancyDetail, error) {
	query := baseVacancyDetailQuery() + `
WHERE v.id = $1
  AND v.company_id = $2;
`

	return scanVacancyDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, vacancyID, companyID))
}

func (r *VacancyRepository) GetByID(ctx context.Context, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	query := baseVacancyDetailQuery() + `
WHERE v.id = $1;
`

	return scanVacancyDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, vacancyID))
}

func (r *VacancyRepository) GetByIDAndCompanyIDForUpdate(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID) (*domain.VacancyDetail, error) {
	query := baseVacancyDetailQuery() + `
WHERE v.id = $1
  AND v.company_id = $2
FOR UPDATE OF v;
`

	return scanVacancyDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, vacancyID, companyID))
}

func (r *VacancyRepository) GetPublishedByID(ctx context.Context, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	query := baseVacancyDetailQuery() + `
WHERE v.id = $1
  AND v.status = 'published';
`

	return scanVacancyDetail(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, vacancyID))
}

func (r *VacancyRepository) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM vacancies WHERE slug = $1);`

	var exists bool
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("check vacancy slug existence: %w", err)
	}

	return exists, nil
}

func (r *VacancyRepository) ListByCompanyID(ctx context.Context, params domain.RecruiterVacancyListParams) ([]domain.VacancySummary, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, fmt.Sprintf("v.company_id = $%d", addArg(params.CompanyID)))
	if status := strings.TrimSpace(params.Status); status != "" {
		conditions = append(conditions, fmt.Sprintf("v.status = $%d", addArg(status)))
	}

	query := vacancySummarySelect() + `
WHERE ` + strings.Join(conditions, " AND ") + `
ORDER BY ` + recruiterOrderClause(params.Sort) + `
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list recruiter vacancies: %w", err)
	}
	defer rows.Close()

	return scanVacancySummaries(rows)
}

func (r *VacancyRepository) ListPublic(ctx context.Context, params domain.PublicVacancyListParams) ([]domain.VacancySummary, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, "v.status = 'published'")

	queryText := strings.TrimSpace(params.Query)
	if queryText != "" {
		patternIdx := addArg("%" + queryText + "%")
		conditions = append(conditions, fmt.Sprintf(
			"(v.title ILIKE $%[1]d OR COALESCE(v.department, '') ILIKE $%[1]d OR COALESCE(v.description, '') ILIKE $%[1]d OR c.name ILIKE $%[1]d)",
			patternIdx,
		))
	}

	if params.City != "" {
		conditions = append(conditions, fmt.Sprintf("v.city ILIKE $%d", addArg(params.City)))
	}

	if params.Country != "" {
		conditions = append(conditions, fmt.Sprintf("v.country ILIKE $%d", addArg(params.Country)))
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

	if params.SalaryMin != nil {
		conditions = append(conditions, fmt.Sprintf("COALESCE(v.salary_max, v.salary_min) >= $%d", addArg(*params.SalaryMin)))
	}

	if params.SalaryMax != nil {
		conditions = append(conditions, fmt.Sprintf("COALESCE(v.salary_min, v.salary_max) <= $%d", addArg(*params.SalaryMax)))
	}

	if params.CompanyID != nil {
		conditions = append(conditions, fmt.Sprintf("v.company_id = $%d", addArg(*params.CompanyID)))
	}

	if category := strings.TrimSpace(params.Category); category != "" {
		conditions = append(conditions, fmt.Sprintf("(%s) = $%d", vacancyCategoryCaseExpr(), addArg(category)))
	}

	orderBy := publicOrderClause(params.Sort)
	if params.Sort == "relevance" && queryText != "" {
		exactIdx := addArg(queryText)
		orderBy = fmt.Sprintf(
			`CASE
				WHEN LOWER(v.title) = LOWER($%[1]d) THEN 0
				WHEN LOWER(v.title) LIKE LOWER($%[1]d) || '%%' THEN 1
				WHEN LOWER(c.name) = LOWER($%[1]d) THEN 2
				ELSE 3
			END, v.published_at DESC, v.created_at DESC, v.id DESC`,
			exactIdx,
		)
	}

	query := vacancySummarySelect() + `
WHERE ` + strings.Join(conditions, " AND ") + `
ORDER BY ` + orderBy + `
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list public vacancies: %w", err)
	}
	defer rows.Close()

	return scanVacancySummaries(rows)
}

func (r *VacancyRepository) ListSalaryInsights(ctx context.Context, params domain.SalaryInsightParams) ([]domain.SalaryInsight, error) {
	var (
		args       []any
		conditions []string
	)

	addArg := func(value any) int {
		args = append(args, value)
		return len(args)
	}

	conditions = append(conditions, "v.status = 'published'")
	conditions = append(conditions, "v.salary_min IS NOT NULL")
	conditions = append(conditions, "v.salary_max IS NOT NULL")
	conditions = append(conditions, "v.salary_min > 0")
	conditions = append(conditions, "v.salary_max > 0")
	conditions = append(conditions, "v.salary_max >= v.salary_min")

	if queryText := strings.TrimSpace(params.Query); queryText != "" {
		patternIdx := addArg("%" + queryText + "%")
		conditions = append(conditions, fmt.Sprintf("(v.title ILIKE $%[1]d OR COALESCE(v.department, '') ILIKE $%[1]d)", patternIdx))
	}
	if location := strings.TrimSpace(params.Location); location != "" {
		patternIdx := addArg("%" + location + "%")
		conditions = append(conditions, fmt.Sprintf("(COALESCE(v.city, '') ILIKE $%[1]d OR COALESCE(v.country, '') ILIKE $%[1]d)", patternIdx))
	}
	if params.SeniorityLevel != "" {
		conditions = append(conditions, fmt.Sprintf("v.seniority_level = $%d", addArg(params.SeniorityLevel)))
	}
	if params.WorkplaceType != "" {
		conditions = append(conditions, fmt.Sprintf("v.workplace_type = $%d", addArg(params.WorkplaceType)))
	}

	query := `
SELECT
	v.title,
	COALESCE(v.city, '') AS city,
	COALESCE(v.country, '') AS country,
	TRIM(BOTH ', ' FROM CONCAT(COALESCE(NULLIF(v.city, ''), ''), CASE WHEN COALESCE(v.city, '') <> '' AND COALESCE(v.country, '') <> '' THEN ', ' ELSE '' END, COALESCE(NULLIF(v.country, ''), ''))) AS location,
	COALESCE(v.seniority_level, ''),
	COALESCE(v.workplace_type, ''),
	COALESCE(NULLIF(v.salary_currency, ''), 'USD') AS currency,
	ROUND(AVG(v.salary_min))::INT AS average_min,
	ROUND(AVG(v.salary_max))::INT AS average_max,
	MIN(v.salary_min)::INT AS lowest_min,
	MAX(v.salary_max)::INT AS highest_max,
	COUNT(*)::INT AS job_count
FROM vacancies v
WHERE ` + strings.Join(conditions, " AND ") + `
GROUP BY v.title, v.city, v.country, v.seniority_level, v.workplace_type, currency
ORDER BY job_count DESC, average_max DESC, lower(v.title) ASC
LIMIT $` + fmt.Sprint(addArg(params.Limit)) + ` OFFSET $` + fmt.Sprint(addArg(params.Offset)) + `;
`

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list salary insights: %w", err)
	}
	defer rows.Close()

	items := make([]domain.SalaryInsight, 0)
	for rows.Next() {
		var item domain.SalaryInsight
		if err := rows.Scan(
			&item.RoleTitle,
			&item.City,
			&item.Country,
			&item.Location,
			&item.SeniorityLevel,
			&item.WorkplaceType,
			&item.Currency,
			&item.AverageMin,
			&item.AverageMax,
			&item.LowestMin,
			&item.HighestMax,
			&item.JobCount,
		); err != nil {
			return nil, fmt.Errorf("scan salary insight: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate salary insights: %w", err)
	}

	return items, nil
}

func (r *VacancyRepository) GetHomeStats(ctx context.Context) (*domain.HomeStats, error) {
	const query = `
SELECT
    (SELECT COUNT(*)::INT FROM vacancies WHERE status = 'published') AS published_roles,
    (SELECT COUNT(DISTINCT company_id)::INT FROM vacancies WHERE status = 'published' AND company_id IS NOT NULL) AS companies_hiring,
    (SELECT COUNT(*)::INT FROM (
        SELECT 1
        FROM vacancies
        WHERE status = 'published'
          AND salary_min IS NOT NULL
          AND salary_max IS NOT NULL
          AND salary_min > 0
          AND salary_max > 0
          AND salary_max >= salary_min
        GROUP BY title,
                 COALESCE(city, ''),
                 COALESCE(country, ''),
                 COALESCE(seniority_level, ''),
                 COALESCE(workplace_type, ''),
                 COALESCE(NULLIF(salary_currency, ''), 'USD')
    ) AS salary_groups) AS salary_benchmarks;
`

	var stats domain.HomeStats
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query).Scan(
		&stats.PublishedRoles,
		&stats.CompaniesHiring,
		&stats.SalaryBenchmarks,
	); err != nil {
		return nil, fmt.Errorf("get home stats: %w", err)
	}

	return &stats, nil
}

func (r *VacancyRepository) ListCategoryStats(ctx context.Context) ([]domain.CategoryStat, error) {
	query := `
WITH categorized AS (
	SELECT ` + vacancyCategoryCaseExpr() + ` AS category_key
	FROM vacancies v
	WHERE v.status = 'published'
)
SELECT category_key, COUNT(*)::INT AS open_count
FROM categorized
GROUP BY category_key
ORDER BY ` + vacancyCategoryOrderExpr("category_key") + `, category_key ASC;
`
	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list category stats: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CategoryStat, 0)
	for rows.Next() {
		var stat domain.CategoryStat
		if err := rows.Scan(&stat.Key, &stat.OpenCount); err != nil {
			return nil, fmt.Errorf("scan category stat: %w", err)
		}
		stat.Label = domain.VacancyCategoryLabel(stat.Key)
		items = append(items, stat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category stats: %w", err)
	}

	return items, nil
}

func vacancyCategoryCaseExpr() string {
	text := vacancyCategoryTextExpr()
	dataExpr := vacancyCategoryMatchExpr(text, []string{
		"data", "analyst", "analytics", "bi", "machine learning", "ml", "ai", "data engineer",
	})
	engineeringExpr := fmt.Sprintf("(%s AND NOT %s)", vacancyCategoryMatchExpr(text, []string{
		"engineer", "engineering", "developer", "frontend", "backend", "fullstack", "full-stack", "software", "golang", "go developer", "react developer", "python developer", "devops", "qa", "tester",
	}), dataExpr)

	return fmt.Sprintf(`CASE
	WHEN %s THEN 'engineering'
	WHEN %s THEN 'design'
	WHEN %s THEN 'product'
	WHEN %s THEN 'data'
	WHEN %s THEN 'marketing'
	WHEN %s THEN 'sales'
	WHEN %s THEN 'customer_success'
	WHEN %s THEN 'operations'
	ELSE 'other'
END`,
		engineeringExpr,
		vacancyCategoryMatchExpr(text, []string{
			"designer", "design", "ui", "ux", "product designer", "ux researcher", "research", "figma",
		}),
		vacancyCategoryMatchExpr(text, []string{
			"product manager", "product owner", "product", "pm",
		}),
		dataExpr,
		vacancyCategoryMatchExpr(text, []string{
			"marketing", "marketer", "seo", "content", "brand", "growth",
		}),
		vacancyCategoryMatchExpr(text, []string{
			"sales", "account executive", "business development", "bdr", "sdr",
		}),
		vacancyCategoryMatchExpr(text, []string{
			"customer success", "support", "customer support", "account manager",
		}),
		vacancyCategoryMatchExpr(text, []string{
			"operations", "ops", "office manager", "hr", "recruiter", "finance",
		}),
	)
}

func vacancyCategoryTextExpr() string {
	return "LOWER(CONCAT_WS(' ', v.title, COALESCE(v.department, '')))"
}

func vacancyCategoryMatchExpr(text string, keywords []string) string {
	conditions := make([]string, 0, len(keywords))
	for _, keyword := range keywords {
		conditions = append(conditions, fmt.Sprintf("%s LIKE %s", text, quoteLikePattern(keyword)))
	}
	return "(" + strings.Join(conditions, " OR ") + ")"
}

func quoteLikePattern(keyword string) string {
	return "'%" + strings.ReplaceAll(strings.ToLower(keyword), "'", "''") + "%'"
}

func vacancyCategoryOrderExpr(column string) string {
	return fmt.Sprintf(`CASE %s
	WHEN 'engineering' THEN 1
	WHEN 'design' THEN 2
	WHEN 'product' THEN 3
	WHEN 'data' THEN 4
	WHEN 'marketing' THEN 5
	WHEN 'sales' THEN 6
	WHEN 'customer_success' THEN 7
	WHEN 'operations' THEN 8
	WHEN 'other' THEN 9
	ELSE 10
END`, column)
}

func baseVacancyDetailQuery() string {
	return `
SELECT
	v.id,
	v.company_id,
	v.created_by_user_id,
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
	COALESCE(v.description, ''),
	COALESCE(v.requirements, ''),
	COALESCE(v.benefits, ''),
	v.status,
	v.published_at,
	v.closed_at,
	v.created_at,
	v.updated_at,
	c.id,
	c.name,
	c.slug,
	COALESCE(c.city, ''),
	COALESCE(c.country, ''),
	COALESCE(c.logo_url, '')
FROM vacancies v
JOIN companies c ON c.id = v.company_id
`
}

func vacancySummarySelect() string {
	return `
SELECT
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
	COALESCE(c.logo_url, ''),
	(SELECT COUNT(*) FROM applications a WHERE a.vacancy_id = v.id AND a.status = 'active')
FROM vacancies v
JOIN companies c ON c.id = v.company_id
`
}

func recruiterOrderClause(sort string) string {
	switch sort {
	case "updated_desc":
		return "v.updated_at DESC, v.id DESC"
	case "published_desc":
		return "v.published_at DESC NULLS LAST, v.id DESC"
	default:
		return "v.created_at DESC, v.id DESC"
	}
}

func publicOrderClause(sort string) string {
	switch sort {
	case "salary_asc":
		return "v.salary_min ASC NULLS LAST, v.published_at DESC, v.id DESC"
	case "salary_desc":
		return "v.salary_max DESC NULLS LAST, v.published_at DESC, v.id DESC"
	default:
		return "v.published_at DESC, v.created_at DESC, v.id DESC"
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanVacancyDetail(scanner rowScanner) (*domain.VacancyDetail, error) {
	var (
		detail          domain.VacancyDetail
		department      string
		employment      string
		workplace       string
		seniority       string
		city            string
		country         string
		salaryMin       pgtype.Int4
		salaryMax       pgtype.Int4
		currency        string
		description     string
		requirements    string
		benefits        string
		publishedAt     pgtype.Timestamptz
		closedAt        pgtype.Timestamptz
		companyCity     string
		companyCntry    string
		companyLogoURL  string
	)

	err := scanner.Scan(
		&detail.Vacancy.ID,
		&detail.Vacancy.CompanyID,
		&detail.Vacancy.CreatedByUserID,
		&detail.Vacancy.Title,
		&detail.Vacancy.Slug,
		&department,
		&employment,
		&workplace,
		&seniority,
		&city,
		&country,
		&salaryMin,
		&salaryMax,
		&currency,
		&description,
		&requirements,
		&benefits,
		&detail.Vacancy.Status,
		&publishedAt,
		&closedAt,
		&detail.Vacancy.CreatedAt,
		&detail.Vacancy.UpdatedAt,
		&detail.Company.ID,
		&detail.Company.Name,
		&detail.Company.Slug,
		&companyCity,
		&companyCntry,
		&companyLogoURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("vacancy not found")
		}

		return nil, fmt.Errorf("scan vacancy detail: %w", err)
	}

	detail.Vacancy.Department = department
	detail.Vacancy.EmploymentType = employment
	detail.Vacancy.WorkplaceType = workplace
	detail.Vacancy.SeniorityLevel = seniority
	detail.Vacancy.City = city
	detail.Vacancy.Country = country
	detail.Vacancy.SalaryMin = intPtrFromInt4(salaryMin)
	detail.Vacancy.SalaryMax = intPtrFromInt4(salaryMax)
	detail.Vacancy.SalaryCurrency = currency
	detail.Vacancy.Description = description
	detail.Vacancy.Requirements = requirements
	detail.Vacancy.Benefits = benefits
	detail.Vacancy.PublishedAt = timePtrFromTimestamptz(publishedAt)
	detail.Vacancy.ClosedAt = timePtrFromTimestamptz(closedAt)
	detail.Company.City = companyCity
	detail.Company.Country = companyCntry
	detail.Company.LogoURL = companyLogoURL

	return &detail, nil
}

func scanVacancySummaries(rows pgx.Rows) ([]domain.VacancySummary, error) {
	summaries := make([]domain.VacancySummary, 0)
	for rows.Next() {
		summary, err := scanVacancySummary(rows)
		if err != nil {
			return nil, err
		}

		summaries = append(summaries, *summary)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vacancy summaries: %w", err)
	}

	return summaries, nil
}

func scanVacancySummary(scanner rowScanner) (*domain.VacancySummary, error) {
	var (
		summary        domain.VacancySummary
		salaryMin      pgtype.Int4
		salaryMax      pgtype.Int4
		publishedAt    pgtype.Timestamptz
		companyCity    string
		companyCntry   string
		companyLogoURL string
	)

	err := scanner.Scan(
		&summary.ID,
		&summary.Title,
		&summary.Slug,
		&summary.Department,
		&summary.EmploymentType,
		&summary.WorkplaceType,
		&summary.SeniorityLevel,
		&summary.City,
		&summary.Country,
		&salaryMin,
		&salaryMax,
		&summary.SalaryCurrency,
		&summary.Status,
		&summary.CreatedAt,
		&publishedAt,
		&summary.UpdatedAt,
		&summary.Company.ID,
		&summary.Company.Name,
		&summary.Company.Slug,
		&companyCity,
		&companyCntry,
		&companyLogoURL,
		&summary.ApplicantCount,
	)
	if err != nil {
		return nil, fmt.Errorf("scan vacancy summary: %w", err)
	}

	summary.SalaryMin = intPtrFromInt4(salaryMin)
	summary.SalaryMax = intPtrFromInt4(salaryMax)
	summary.PublishedAt = timePtrFromTimestamptz(publishedAt)
	summary.Company.City = companyCity
	summary.Company.Country = companyCntry
	summary.Company.LogoURL = companyLogoURL

	return &summary, nil
}

func intPtrFromInt4(value pgtype.Int4) *int {
	if !value.Valid {
		return nil
	}

	v := int(value.Int32)
	return &v
}

func timePtrFromTimestamptz(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}

	v := value.Time
	return &v
}
