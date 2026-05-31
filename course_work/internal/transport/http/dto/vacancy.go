package dto

import "time"

type CreateVacancyRequest struct {
	Title          string `json:"title" validate:"required,max=255"`
	Department     string `json:"department" validate:"omitempty,max=255"`
	EmploymentType string `json:"employment_type" validate:"omitempty,oneof=full_time part_time contract internship"`
	WorkplaceType  string `json:"workplace_type" validate:"omitempty,oneof=remote hybrid on_site"`
	SeniorityLevel string `json:"seniority_level" validate:"omitempty,oneof=junior mid senior lead staff"`
	City           string `json:"city" validate:"omitempty,max=120"`
	Country        string `json:"country" validate:"omitempty,max=120"`
	SalaryMin      *int   `json:"salary_min" validate:"omitempty,min=0"`
	SalaryMax      *int   `json:"salary_max" validate:"omitempty,min=0"`
	SalaryCurrency string `json:"salary_currency" validate:"omitempty,currency"`
	Description    string `json:"description" validate:"omitempty,max=10000"`
	Requirements   string `json:"requirements" validate:"omitempty,max=10000"`
	Benefits       string `json:"benefits" validate:"omitempty,max=10000"`
}

type UpdateVacancyRequest struct {
	Title          *string `json:"title" validate:"omitempty,max=255"`
	Department     *string `json:"department" validate:"omitempty,max=255"`
	EmploymentType *string `json:"employment_type" validate:"omitempty,oneof=full_time part_time contract internship"`
	WorkplaceType  *string `json:"workplace_type" validate:"omitempty,oneof=remote hybrid on_site"`
	SeniorityLevel *string `json:"seniority_level" validate:"omitempty,oneof=junior mid senior lead staff"`
	City           *string `json:"city" validate:"omitempty,max=120"`
	Country        *string `json:"country" validate:"omitempty,max=120"`
	SalaryMin      *int    `json:"salary_min" validate:"omitempty,min=0"`
	SalaryMax      *int    `json:"salary_max" validate:"omitempty,min=0"`
	SalaryCurrency *string `json:"salary_currency" validate:"omitempty,currency"`
	Description    *string `json:"description" validate:"omitempty,max=10000"`
	Requirements   *string `json:"requirements" validate:"omitempty,max=10000"`
	Benefits       *string `json:"benefits" validate:"omitempty,max=10000"`
}

type RecruiterVacancyListQuery struct {
	Status string `query:"status" validate:"omitempty,oneof=draft published closed archived"`
	Sort   string `query:"sort" validate:"omitempty,oneof=newest updated_desc published_desc"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `query:"offset" validate:"omitempty,min=0"`
}

type PublicVacancyListQuery struct {
	Query          string `query:"q" validate:"omitempty,max=255"`
	City           string `query:"city" validate:"omitempty,max=120"`
	Country        string `query:"country" validate:"omitempty,max=120"`
	EmploymentType string `query:"employment_type" validate:"omitempty,oneof=full_time part_time contract internship"`
	WorkplaceType  string `query:"workplace_type" validate:"omitempty,oneof=remote hybrid on_site"`
	SeniorityLevel string `query:"seniority_level" validate:"omitempty,oneof=junior mid senior lead staff"`
	SalaryMin      *int   `query:"salary_min" validate:"omitempty,min=0"`
	SalaryMax      *int   `query:"salary_max" validate:"omitempty,min=0"`
	CompanyID      string `query:"company_id" validate:"omitempty"`
	Category       string `query:"category" validate:"omitempty,oneof=engineering design product data marketing sales customer_success operations other"`
	Sort           string `query:"sort" validate:"omitempty,oneof=newest salary_asc salary_desc relevance"`
	Limit          int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset         int    `query:"offset" validate:"omitempty,min=0"`
}

type SalaryInsightsQuery struct {
	Query          string `query:"q" validate:"omitempty,max=255"`
	Location       string `query:"location" validate:"omitempty,max=255"`
	SeniorityLevel string `query:"level" validate:"omitempty,oneof=junior mid senior lead staff"`
	WorkplaceType  string `query:"workplace" validate:"omitempty,oneof=remote hybrid on_site"`
	Limit          int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset         int    `query:"offset" validate:"omitempty,min=0"`
}

type VacancyCompanySummaryResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	City    string `json:"city"`
	Country string `json:"country"`
	LogoURL string `json:"logo_url,omitempty"`
}

type VacancySummaryResponse struct {
	ID             string                        `json:"id"`
	Title          string                        `json:"title"`
	Slug           string                        `json:"slug"`
	Department     string                        `json:"department"`
	EmploymentType string                        `json:"employment_type"`
	WorkplaceType  string                        `json:"workplace_type"`
	SeniorityLevel string                        `json:"seniority_level"`
	City           string                        `json:"city"`
	Country        string                        `json:"country"`
	SalaryMin      *int                          `json:"salary_min,omitempty"`
	SalaryMax      *int                          `json:"salary_max,omitempty"`
	SalaryCurrency string                        `json:"salary_currency"`
	Status         string                        `json:"status,omitempty"`
	CreatedAt      time.Time                     `json:"created_at"`
	PublishedAt    *time.Time                    `json:"published_at,omitempty"`
	UpdatedAt      time.Time                     `json:"updated_at"`
	Company        VacancyCompanySummaryResponse `json:"company"`
	ApplicantCount int                           `json:"applicant_count"`
}

type VacancyDetailResponse struct {
	ID              string                        `json:"id"`
	CompanyID       string                        `json:"company_id"`
	CreatedByUserID string                        `json:"created_by_user_id"`
	Title           string                        `json:"title"`
	Slug            string                        `json:"slug"`
	Department      string                        `json:"department"`
	EmploymentType  string                        `json:"employment_type"`
	WorkplaceType   string                        `json:"workplace_type"`
	SeniorityLevel  string                        `json:"seniority_level"`
	City            string                        `json:"city"`
	Country         string                        `json:"country"`
	SalaryMin       *int                          `json:"salary_min,omitempty"`
	SalaryMax       *int                          `json:"salary_max,omitempty"`
	SalaryCurrency  string                        `json:"salary_currency"`
	Description     string                        `json:"description"`
	Requirements    string                        `json:"requirements"`
	Benefits        string                        `json:"benefits"`
	Status          string                        `json:"status"`
	PublishedAt     *time.Time                    `json:"published_at,omitempty"`
	ClosedAt        *time.Time                    `json:"closed_at,omitempty"`
	CreatedAt       time.Time                     `json:"created_at"`
	UpdatedAt       time.Time                     `json:"updated_at"`
	Company         VacancyCompanySummaryResponse `json:"company"`
}

type SalaryInsightResponse struct {
	RoleTitle      string `json:"role_title"`
	City           string `json:"city"`
	Country        string `json:"country"`
	Location       string `json:"location"`
	SeniorityLevel string `json:"seniority_level"`
	WorkplaceType  string `json:"workplace_type"`
	Currency       string `json:"currency"`
	AverageMin     int    `json:"average_min"`
	AverageMax     int    `json:"average_max"`
	LowestMin      int    `json:"lowest_min"`
	HighestMax     int    `json:"highest_max"`
	JobCount       int    `json:"job_count"`
}

type CategoryStatResponse struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	OpenCount int    `json:"open_count"`
}

type ListMetaResponse struct {
	Limit      int  `json:"limit"`
	Offset     int  `json:"offset"`
	Returned   int  `json:"returned"`
	NextOffset *int `json:"next_offset,omitempty"`
}

type HomeStatsResponse struct {
	PublishedRoles   int `json:"published_roles"`
	CompaniesHiring  int `json:"companies_hiring"`
	SalaryBenchmarks int `json:"salary_benchmarks"`
}
