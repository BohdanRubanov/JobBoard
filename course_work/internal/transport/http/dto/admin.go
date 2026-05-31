package dto

import "time"

type AdminMeResponse struct {
	Email   string `json:"email"`
	IsAdmin bool   `json:"is_admin"`
}

type AdminOverviewResponse struct {
	TotalUsers         int `json:"total_users"`
	TotalCandidates    int `json:"total_candidates"`
	TotalRecruiters    int `json:"total_recruiters"`
	TotalCompanies     int `json:"total_companies"`
	PublishedVacancies int `json:"published_vacancies"`
	DraftVacancies     int `json:"draft_vacancies"`
	ArchivedVacancies  int `json:"archived_vacancies"`
	TotalApplications  int `json:"total_applications"`
	NewUsersThisWeek   int `json:"new_users_this_week"`
	NewAppsThisWeek    int `json:"new_apps_this_week"`
}

type AdminUserSummaryResponse struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AdminUserDetailResponse struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	AvatarURL       string     `json:"avatar_url,omitempty"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	SessionsCount   int        `json:"sessions_count"`
	FirstName       string     `json:"first_name,omitempty"`
	LastName        string     `json:"last_name,omitempty"`
	Title           string     `json:"title,omitempty"`
}

type AdminCandidateSummaryResponse struct {
	UserID            string    `json:"user_id"`
	Email             string    `json:"email"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Status            string    `json:"status"`
	CurrentTitle      string    `json:"current_title"`
	City              string    `json:"city"`
	Country           string    `json:"country"`
	SkillsCount       int       `json:"skills_count"`
	ApplicationsCount int       `json:"applications_count"`
	HasResume         bool      `json:"has_resume"`
	CreatedAt         time.Time `json:"created_at"`
}

type AdminRecruiterSummaryResponse struct {
	UserID            string    `json:"user_id"`
	Email             string    `json:"email"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Status            string    `json:"status"`
	CompanyID         *string   `json:"company_id,omitempty"`
	CompanyName       string    `json:"company_name"`
	VacanciesCount    int       `json:"vacancies_count"`
	ApplicationsCount int       `json:"applications_count"`
	CreatedAt         time.Time `json:"created_at"`
}

type AdminCompanySummaryResponse struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	LogoURL         string    `json:"logo_url,omitempty"`
	Industry        string    `json:"industry"`
	City            string    `json:"city"`
	Country         string    `json:"country"`
	SizeRange       string    `json:"size_range"`
	Status          string    `json:"status"`
	VacanciesCount  int       `json:"vacancies_count"`
	RecruitersCount int       `json:"recruiters_count"`
	CreatedAt       time.Time `json:"created_at"`
}

type AdminCompanyDetailResponse struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	LogoURL         string    `json:"logo_url,omitempty"`
	Description     string    `json:"description"`
	WebsiteURL      string    `json:"website_url"`
	Industry        string    `json:"industry"`
	City            string    `json:"city"`
	Country         string    `json:"country"`
	SizeRange       string    `json:"size_range"`
	Status          string    `json:"status"`
	VacanciesCount  int       `json:"vacancies_count"`
	RecruitersCount int       `json:"recruiters_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type AdminVacancySummaryResponse struct {
	ID                string     `json:"id"`
	Title             string     `json:"title"`
	CompanyID         string     `json:"company_id"`
	CompanyName       string     `json:"company_name"`
	CompanyLogoURL    string     `json:"company_logo_url,omitempty"`
	Status            string     `json:"status"`
	EmploymentType    string     `json:"employment_type"`
	WorkplaceType     string     `json:"workplace_type"`
	SeniorityLevel    string     `json:"seniority_level"`
	City              string     `json:"city"`
	Country           string     `json:"country"`
	SalaryMin         *int       `json:"salary_min,omitempty"`
	SalaryMax         *int       `json:"salary_max,omitempty"`
	SalaryCurrency    string     `json:"salary_currency"`
	ApplicationsCount int        `json:"applications_count"`
	CreatedAt         time.Time  `json:"created_at"`
	PublishedAt       *time.Time `json:"published_at,omitempty"`
}

type AdminApplicationSummaryResponse struct {
	ID              string    `json:"id"`
	VacancyID       string    `json:"vacancy_id"`
	VacancyTitle    string    `json:"vacancy_title"`
	CompanyID       string    `json:"company_id"`
	CompanyName     string    `json:"company_name"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty"`
	CandidateUserID string    `json:"candidate_user_id"`
	CandidateEmail  string    `json:"candidate_email"`
	CandidateName   string    `json:"candidate_name"`
	Stage           string    `json:"stage"`
	Status          string    `json:"status"`
	AppliedAt       time.Time `json:"applied_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type AdminApplicationDetailResponse struct {
	ID              string     `json:"id"`
	VacancyID       string     `json:"vacancy_id"`
	VacancyTitle    string     `json:"vacancy_title"`
	CompanyID       string     `json:"company_id"`
	CompanyName     string     `json:"company_name"`
	CompanyLogoURL  string     `json:"company_logo_url,omitempty"`
	CandidateUserID string     `json:"candidate_user_id"`
	CandidateEmail  string     `json:"candidate_email"`
	CandidateName   string     `json:"candidate_name"`
	CoverLetter     string     `json:"cover_letter"`
	Stage           string     `json:"stage"`
	Status          string     `json:"status"`
	AppliedAt       time.Time  `json:"applied_at"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type AdminTopCompanyResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	VacancyCount int    `json:"vacancy_count"`
}

type AdminDailyCountResponse struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type AdminAnalyticsResponse struct {
	TotalUsers              int                       `json:"total_users"`
	TotalCandidates         int                       `json:"total_candidates"`
	TotalRecruiters         int                       `json:"total_recruiters"`
	TotalCompanies          int                       `json:"total_companies"`
	TotalVacancies          int                       `json:"total_vacancies"`
	PublishedVacancies      int                       `json:"published_vacancies"`
	DraftVacancies          int                       `json:"draft_vacancies"`
	ArchivedVacancies       int                       `json:"archived_vacancies"`
	ClosedVacancies         int                       `json:"closed_vacancies"`
	TotalApplications       int                       `json:"total_applications"`
	AppsByStage             map[string]int            `json:"apps_by_stage"`
	TopCompaniesByVacancies []AdminTopCompanyResponse `json:"top_companies_by_vacancies"`
	NewUsersLast7Days       []AdminDailyCountResponse `json:"new_users_last_7_days"`
	NewVacanciesLast7Days   []AdminDailyCountResponse `json:"new_vacancies_last_7_days"`
}

type AdminListQuery struct {
	Query  string `query:"q"`
	Role   string `query:"role"`
	Status string `query:"status"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `query:"offset" validate:"omitempty,min=0"`
}

type AdminVacancyListQuery struct {
	Query          string `query:"q"`
	Status         string `query:"status" validate:"omitempty,oneof=draft published closed archived"`
	CompanyID      string `query:"company_id"`
	EmploymentType string `query:"employment_type" validate:"omitempty,oneof=full_time part_time contract internship"`
	WorkplaceType  string `query:"workplace_type" validate:"omitempty,oneof=remote hybrid on_site"`
	SeniorityLevel string `query:"seniority_level" validate:"omitempty,oneof=junior mid senior lead staff"`
	Limit          int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset         int    `query:"offset" validate:"omitempty,min=0"`
}

type AdminApplicationListQuery struct {
	VacancyID   string `query:"vacancy_id"`
	CompanyID   string `query:"company_id"`
	CandidateID string `query:"candidate_id"`
	Stage       string `query:"stage" validate:"omitempty,oneof=submitted reviewing interview offer hired rejected"`
	Status      string `query:"status" validate:"omitempty,oneof=active withdrawn rejected hired"`
	Limit       int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset      int    `query:"offset" validate:"omitempty,min=0"`
}

type AdminListMetaResponse struct {
	Total      int  `json:"total"`
	Limit      int  `json:"limit"`
	Offset     int  `json:"offset"`
	NextOffset *int `json:"next_offset,omitempty"`
}
