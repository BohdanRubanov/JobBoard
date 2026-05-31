package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AdminOverview struct {
	TotalUsers         int
	TotalCandidates    int
	TotalRecruiters    int
	TotalCompanies     int
	PublishedVacancies int
	DraftVacancies     int
	ArchivedVacancies  int
	TotalApplications  int
	NewUsersThisWeek   int
	NewAppsThisWeek    int
}

type AdminUserSummary struct {
	ID          uuid.UUID
	Email       string
	Role        string
	Status      string
	LastLoginAt *time.Time
	CreatedAt   time.Time
}

type AdminUserDetail struct {
	ID              uuid.UUID
	Email           string
	Role            string
	Status          string
	AvatarURL       string
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	SessionsCount   int
	FirstName       string
	LastName        string
	Title           string
}

type AdminCandidateSummary struct {
	UserID            uuid.UUID
	Email             string
	FirstName         string
	LastName          string
	Status            string
	CurrentTitle      string
	City              string
	Country           string
	SkillsCount       int
	ApplicationsCount int
	HasResume         bool
	CreatedAt         time.Time
}

type AdminRecruiterSummary struct {
	UserID            uuid.UUID
	Email             string
	FirstName         string
	LastName          string
	Status            string
	CompanyID         *uuid.UUID
	CompanyName       string
	VacanciesCount    int
	ApplicationsCount int
	CreatedAt         time.Time
}

type AdminCompanySummary struct {
	ID              uuid.UUID
	Name            string
	Slug            string
	LogoURL         string
	Industry        string
	City            string
	Country         string
	SizeRange       string
	Status          string
	VacanciesCount  int
	RecruitersCount int
	CreatedAt       time.Time
}

type AdminCompanyDetail struct {
	ID              uuid.UUID
	Name            string
	Slug            string
	LogoURL         string
	Description     string
	WebsiteURL      string
	Industry        string
	City            string
	Country         string
	SizeRange       string
	Status          string
	VacanciesCount  int
	RecruitersCount int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AdminVacancySummary struct {
	ID                uuid.UUID
	Title             string
	CompanyID         uuid.UUID
	CompanyName       string
	CompanyLogoURL    string
	Status            string
	EmploymentType    string
	WorkplaceType     string
	SeniorityLevel    string
	City              string
	Country           string
	SalaryMin         *int
	SalaryMax         *int
	SalaryCurrency    string
	ApplicationsCount int
	CreatedAt         time.Time
	PublishedAt       *time.Time
}

type AdminApplicationSummary struct {
	ID              uuid.UUID
	VacancyID       uuid.UUID
	VacancyTitle    string
	CompanyID       uuid.UUID
	CompanyName     string
	CompanyLogoURL  string
	CandidateUserID uuid.UUID
	CandidateEmail  string
	CandidateName   string
	Stage           string
	Status          string
	AppliedAt       time.Time
	UpdatedAt       time.Time
}

type AdminApplicationDetail struct {
	ID              uuid.UUID
	VacancyID       uuid.UUID
	VacancyTitle    string
	CompanyID       uuid.UUID
	CompanyName     string
	CompanyLogoURL  string
	CandidateUserID uuid.UUID
	CandidateEmail  string
	CandidateName   string
	CoverLetter     string
	Stage           string
	Status          string
	AppliedAt       time.Time
	ReviewedAt      *time.Time
	UpdatedAt       time.Time
}

type AdminAnalytics struct {
	TotalUsers              int
	TotalCandidates         int
	TotalRecruiters         int
	TotalCompanies          int
	TotalVacancies          int
	PublishedVacancies      int
	DraftVacancies          int
	ArchivedVacancies       int
	ClosedVacancies         int
	TotalApplications       int
	AppsByStage             map[string]int
	TopCompaniesByVacancies []AdminTopCompany
	NewUsersLast7Days       []AdminDailyCount
	NewVacanciesLast7Days   []AdminDailyCount
}

type AdminTopCompany struct {
	ID           uuid.UUID
	Name         string
	VacancyCount int
}

type AdminDailyCount struct {
	Date  string
	Count int
}

type AdminListParams struct {
	Query  string
	Role   string
	Status string
	Limit  int
	Offset int
}

type AdminVacancyListParams struct {
	Query          string
	Status         string
	CompanyID      string
	EmploymentType string
	WorkplaceType  string
	SeniorityLevel string
	Limit          int
	Offset         int
}

type AdminApplicationListParams struct {
	VacancyID   string
	CompanyID   string
	CandidateID string
	Stage       string
	Status      string
	Limit       int
	Offset      int
}

type AdminRepository interface {
	GetOverview(ctx context.Context) (*AdminOverview, error)
	ListUsers(ctx context.Context, params AdminListParams) ([]AdminUserSummary, int, error)
	GetUserDetail(ctx context.Context, userID uuid.UUID) (*AdminUserDetail, error)
	BlockUser(ctx context.Context, userID uuid.UUID) error
	UnblockUser(ctx context.Context, userID uuid.UUID) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	ListCandidates(ctx context.Context, params AdminListParams) ([]AdminCandidateSummary, int, error)
	ListRecruiters(ctx context.Context, params AdminListParams) ([]AdminRecruiterSummary, int, error)
	ListCompanies(ctx context.Context, params AdminListParams) ([]AdminCompanySummary, int, error)
	GetCompanyDetail(ctx context.Context, companyID uuid.UUID) (*AdminCompanyDetail, error)
	DeleteCompany(ctx context.Context, companyID uuid.UUID) error
	ListVacancies(ctx context.Context, params AdminVacancyListParams) ([]AdminVacancySummary, int, error)
	PublishVacancy(ctx context.Context, vacancyID uuid.UUID) error
	ArchiveVacancy(ctx context.Context, vacancyID uuid.UUID) error
	UnpublishVacancy(ctx context.Context, vacancyID uuid.UUID) error
	DeleteVacancy(ctx context.Context, vacancyID uuid.UUID) error
	ListApplications(ctx context.Context, params AdminApplicationListParams) ([]AdminApplicationSummary, int, error)
	GetApplicationDetail(ctx context.Context, appID uuid.UUID) (*AdminApplicationDetail, error)
	GetAnalytics(ctx context.Context) (*AdminAnalytics, error)
}
