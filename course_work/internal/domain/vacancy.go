package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	VacancyStatusDraft     = "draft"
	VacancyStatusPublished = "published"
	VacancyStatusClosed    = "closed"
	VacancyStatusArchived  = "archived"

	VacancyEmploymentTypeFullTime   = "full_time"
	VacancyEmploymentTypePartTime   = "part_time"
	VacancyEmploymentTypeContract   = "contract"
	VacancyEmploymentTypeInternship = "internship"

	VacancyWorkplaceTypeRemote = "remote"
	VacancyWorkplaceTypeHybrid = "hybrid"
	VacancyWorkplaceTypeOnSite = "on_site"

	VacancySeniorityLevelJunior = "junior"
	VacancySeniorityLevelMid    = "mid"
	VacancySeniorityLevelSenior = "senior"
	VacancySeniorityLevelLead   = "lead"
	VacancySeniorityLevelStaff  = "staff"
)

type Vacancy struct {
	ID              uuid.UUID
	CompanyID       uuid.UUID
	CreatedByUserID uuid.UUID
	Title           string
	Slug            string
	Department      string
	EmploymentType  string
	WorkplaceType   string
	SeniorityLevel  string
	City            string
	Country         string
	SalaryMin       *int
	SalaryMax       *int
	SalaryCurrency  string
	Description     string
	Requirements    string
	Benefits        string
	Status          string
	PublishedAt     *time.Time
	ClosedAt        *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type VacancyCompanySummary struct {
	ID      uuid.UUID
	Name    string
	Slug    string
	City    string
	Country string
	LogoURL string
}

type VacancySummary struct {
	ID             uuid.UUID
	Title          string
	Slug           string
	Department     string
	EmploymentType string
	WorkplaceType  string
	SeniorityLevel string
	City           string
	Country        string
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency string
	Status         string
	CreatedAt      time.Time
	PublishedAt    *time.Time
	UpdatedAt      time.Time
	Company        VacancyCompanySummary
	ApplicantCount int
}

type VacancyDetail struct {
	Vacancy Vacancy
	Company VacancyCompanySummary
}

type SalaryInsight struct {
	RoleTitle      string
	City           string
	Country        string
	Location       string
	SeniorityLevel string
	WorkplaceType  string
	Currency       string
	AverageMin     int
	AverageMax     int
	LowestMin      int
	HighestMax     int
	JobCount       int
}

type RecruiterVacancyListParams struct {
	CompanyID uuid.UUID
	Status    string
	Sort      string
	Limit     int
	Offset    int
}

type PublicVacancyListParams struct {
	Query          string
	City           string
	Country        string
	EmploymentType string
	WorkplaceType  string
	SeniorityLevel string
	SalaryMin      *int
	SalaryMax      *int
	CompanyID      *uuid.UUID
	Category       string
	Sort           string
	Limit          int
	Offset         int
}

type SalaryInsightParams struct {
	Query          string
	Location       string
	SeniorityLevel string
	WorkplaceType  string
	Limit          int
	Offset         int
}

type CategoryStat struct {
	Key       string
	Label     string
	OpenCount int
}

type HomeStats struct {
	PublishedRoles   int
	CompaniesHiring  int
	SalaryBenchmarks int
}

type VacancyRepository interface {
	Create(ctx context.Context, vacancy *Vacancy) error
	Update(ctx context.Context, vacancy *Vacancy) error
	GetByID(ctx context.Context, vacancyID uuid.UUID) (*VacancyDetail, error)
	GetByIDAndCompanyID(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID) (*VacancyDetail, error)
	GetByIDAndCompanyIDForUpdate(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID) (*VacancyDetail, error)
	ListByCompanyID(ctx context.Context, params RecruiterVacancyListParams) ([]VacancySummary, error)
	ListPublic(ctx context.Context, params PublicVacancyListParams) ([]VacancySummary, error)
	ListSalaryInsights(ctx context.Context, params SalaryInsightParams) ([]SalaryInsight, error)
	ListCategoryStats(ctx context.Context) ([]CategoryStat, error)
	GetHomeStats(ctx context.Context) (*HomeStats, error)
	GetPublishedByID(ctx context.Context, vacancyID uuid.UUID) (*VacancyDetail, error)
	ExistsBySlug(ctx context.Context, slug string) (bool, error)
}

func (v Vacancy) CanBeEdited() bool {
	return v.Status == VacancyStatusDraft || v.Status == VacancyStatusPublished
}

func (v Vacancy) CanBePublished() bool {
	return v.Status == VacancyStatusDraft
}

func (v Vacancy) CanBeClosed() bool {
	return v.Status == VacancyStatusPublished
}

func (v Vacancy) CanBeArchived() bool {
	return v.Status == VacancyStatusDraft || v.Status == VacancyStatusClosed
}

func (v Vacancy) PublishValidationErrors() map[string]string {
	errors := make(map[string]string)

	if strings.TrimSpace(v.Title) == "" {
		errors["title"] = "назва є обов'язковою"
	}

	if strings.TrimSpace(v.EmploymentType) == "" {
		errors["employment_type"] = "тип зайнятості є обов'язковим"
	}

	if strings.TrimSpace(v.WorkplaceType) == "" {
		errors["workplace_type"] = "формат роботи є обов'язковим"
	}

	if strings.TrimSpace(v.Description) == "" {
		errors["description"] = "опис є обов'язковим"
	}

	if v.WorkplaceType != VacancyWorkplaceTypeRemote {
		if strings.TrimSpace(v.City) == "" {
			errors["city"] = "місто є обов'язковим для офісних або гібридних вакансій"
		}

		if strings.TrimSpace(v.Country) == "" {
			errors["country"] = "країна є обов'язковою для офісних або гібридних вакансій"
		}
	}

	if v.SalaryMin != nil && *v.SalaryMin < 0 {
		errors["salary_min"] = "salary min must be non-negative"
	}

	if v.SalaryMax != nil && *v.SalaryMax < 0 {
		errors["salary_max"] = "salary max must be non-negative"
	}

	if v.SalaryMax == nil {
		errors["salary_max"] = "максимальна зарплата є обов'язковою перед публікацією"
	}

	if v.SalaryMin != nil && v.SalaryMax != nil && *v.SalaryMin > *v.SalaryMax {
		errors["salary_max"] = "salary max must be greater than or equal to salary min"
	}

	if requirementCount(v.Requirements) < 3 {
		errors["requirements"] = "потрібно щонайменше 3 вимоги перед публікацією"
	}

	return errors
}

func requirementCount(value string) int {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == ';' || r == '•'
	})
	count := 0
	for _, part := range parts {
		trimmed := strings.Trim(strings.TrimSpace(part), "-* ")
		if trimmed != "" {
			count++
		}
	}
	return count
}
