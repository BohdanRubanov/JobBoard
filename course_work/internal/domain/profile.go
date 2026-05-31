package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	CompanyStatusActive = "active"
)

type CandidateProfile struct {
	UserID            uuid.UUID
	FirstName         string
	LastName          string
	Headline          string
	Bio               string
	Phone             string
	City              string
	Country           string
	CurrentTitle      string
	YearsExperience   *int
	ExpectedSalaryMin *int
	ExpectedSalaryMax *int
	SalaryCurrency    string
	LinkedInURL       string
	PortfolioURL      string
	AvatarFileID      *uuid.UUID
	AvatarURL         string
	AvatarFile        *File
	ResumeFileID      *uuid.UUID
	ResumeFile        *File
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CandidateSkill struct {
	ID              uuid.UUID
	CandidateUserID uuid.UUID
	Name            string
	CreatedAt       time.Time
}

type CandidateExperience struct {
	ID              uuid.UUID
	CandidateUserID uuid.UUID
	Title           string
	Company         string
	StartDate       string
	EndDate         string
	Description     string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CandidateEducation struct {
	ID              uuid.UUID
	CandidateUserID uuid.UUID
	Institution     string
	Degree          string
	FieldOfStudy    string
	StartYear       *int
	EndYear         *int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type RecruiterProfile struct {
	UserID       uuid.UUID
	CompanyID    uuid.UUID
	FirstName    string
	LastName     string
	JobTitle     string
	Phone        string
	AvatarFileID *uuid.UUID
	AvatarURL    string
	AvatarFile   *File
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Company struct {
	ID                 uuid.UUID
	Name               string
	Slug               string
	Description        string
	WebsiteURL         string
	Industry           string
	SizeRange          string
	Country            string
	City               string
	Status             string
	LogoURL            string
	CreatedByUserID    uuid.UUID
	OpenVacanciesCount int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type CompanyListParams struct {
	Query     string
	Location  string
	Industry  string
	SizeRange string
	Limit     int
	Offset    int
}

type CandidateProfileRepository interface {
	Create(ctx context.Context, profile *CandidateProfile) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*CandidateProfile, error)
	Update(ctx context.Context, profile *CandidateProfile) error
	SetResumeFileID(ctx context.Context, userID uuid.UUID, fileID uuid.UUID) error
	ListSkills(ctx context.Context, userID uuid.UUID) ([]CandidateSkill, error)
	CreateSkill(ctx context.Context, skill *CandidateSkill) error
	DeleteSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) error
	ListExperience(ctx context.Context, userID uuid.UUID) ([]CandidateExperience, error)
	CreateExperience(ctx context.Context, experience *CandidateExperience) error
	UpdateExperience(ctx context.Context, experience *CandidateExperience) error
	DeleteExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) error
	ListEducation(ctx context.Context, userID uuid.UUID) ([]CandidateEducation, error)
	CreateEducation(ctx context.Context, education *CandidateEducation) error
	UpdateEducation(ctx context.Context, education *CandidateEducation) error
	DeleteEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) error
}

type RecruiterProfileRepository interface {
	Create(ctx context.Context, profile *RecruiterProfile) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*RecruiterProfile, error)
	Update(ctx context.Context, profile *RecruiterProfile) error
}

type CompanyRepository interface {
	Create(ctx context.Context, company *Company) error
	ExistsBySlug(ctx context.Context, slug string) (bool, error)
	GetByCreatedByUserID(ctx context.Context, userID uuid.UUID) (*Company, error)
	GetByID(ctx context.Context, companyID uuid.UUID) (*Company, error)
	ListPublic(ctx context.Context, params CompanyListParams) ([]Company, error)
	Update(ctx context.Context, company *Company) error
	SetLogoURL(ctx context.Context, companyID uuid.UUID, logoURL string) error
}
