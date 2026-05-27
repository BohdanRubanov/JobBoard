package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	ApplicationStageSubmitted = "submitted"
	ApplicationStageReviewing = "reviewing"
	ApplicationStageInterview = "interview"
	ApplicationStageOffer     = "offer"
	ApplicationStageHired     = "hired"
	ApplicationStageRejected  = "rejected"

	ApplicationStatusActive    = "active"
	ApplicationStatusWithdrawn = "withdrawn"
	ApplicationStatusRejected  = "rejected"
	ApplicationStatusHired     = "hired"
)

type Application struct {
	ID              uuid.UUID
	VacancyID       uuid.UUID
	CandidateUserID uuid.UUID
	ResumeFileID    *uuid.UUID
	CoverLetter     string
	Stage           string
	Status          string
	AppliedAt       time.Time
	ReviewedAt      *time.Time
	UpdatedAt       time.Time
}

const (
	InterviewStatusScheduled   = "scheduled"
	InterviewStatusRescheduled = "rescheduled"
	InterviewStatusCancelled   = "cancelled"
	InterviewStatusCompleted   = "completed"
)

type Interview struct {
	ID              uuid.UUID
	ApplicationID   uuid.UUID
	VacancyID       uuid.UUID
	CandidateUserID uuid.UUID
	RecruiterUserID uuid.UUID
	CompanyID       uuid.UUID
	ScheduledAt     time.Time
	DurationMinutes int
	Location        string
	MeetingURL      string
	Notes           string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CancelledAt     *time.Time
}

type ApplicationCandidateSummary struct {
	UserID       uuid.UUID
	Email        string
	FirstName    string
	LastName     string
	CurrentTitle string
	Phone        string
	City         string
	Country      string
	Skills       []CandidateSkill
}

type CandidateApplicationSummary struct {
	Application Application
	Vacancy     VacancySummary
}

type ApplicationDetail struct {
	Application Application
	Vacancy     VacancySummary
	Candidate   ApplicationCandidateSummary
	ResumeFile  *File
	Interviews  []Interview
}

type ApplicantSummary struct {
	Application Application
	Candidate   ApplicationCandidateSummary
	HasResume   bool
	MatchScore  *int
}

type ApplicantExportRow struct {
	ApplicationID  uuid.UUID
	CandidateName  string
	CandidateEmail string
	CandidatePhone string
	CandidateTitle string
	Stage          string
	Status         string
	MatchScore     *int
	AppliedAt      time.Time
	ResumeFilename string
	Skills         []string
	VacancyTitle   string
}

type CandidateApplicationListParams struct {
	CandidateUserID uuid.UUID
	Status          string
	Stage           string
	Limit           int
	Offset          int
}

type RecruiterApplicantListParams struct {
	VacancyID uuid.UUID
	CompanyID uuid.UUID
	Query     string
	Stage     string
	Status    string
	Sort      string
	Limit     int
	Offset    int
}

type ApplicationRepository interface {
	Create(ctx context.Context, application *Application) error
	GetByID(ctx context.Context, applicationID uuid.UUID) (*ApplicationDetail, error)
	GetByCandidateID(ctx context.Context, applicationID uuid.UUID, candidateUserID uuid.UUID) (*ApplicationDetail, error)
	GetByCandidateIDForUpdate(ctx context.Context, applicationID uuid.UUID, candidateUserID uuid.UUID) (*ApplicationDetail, error)
	GetByRecruiterCompanyID(ctx context.Context, applicationID uuid.UUID, companyID uuid.UUID) (*ApplicationDetail, error)
	GetByRecruiterCompanyIDForUpdate(ctx context.Context, applicationID uuid.UUID, companyID uuid.UUID) (*ApplicationDetail, error)
	ListByCandidateID(ctx context.Context, params CandidateApplicationListParams) ([]CandidateApplicationSummary, error)
	ListApplicants(ctx context.Context, params RecruiterApplicantListParams) ([]ApplicantSummary, error)
	ListApplicantExportRows(ctx context.Context, params RecruiterApplicantListParams) ([]ApplicantExportRow, error)
	Update(ctx context.Context, application *Application) error
}

type InterviewRepository interface {
	Create(ctx context.Context, interview *Interview) error
	GetByID(ctx context.Context, interviewID uuid.UUID) (*Interview, error)
	ListByApplicationID(ctx context.Context, applicationID uuid.UUID) ([]Interview, error)
	Update(ctx context.Context, interview *Interview) error
}

func (a Application) CanWithdraw() bool {
	return a.Status == ApplicationStatusActive &&
		a.Stage != ApplicationStageHired &&
		a.Stage != ApplicationStageRejected
}

func (a Application) CanMoveToStage(nextStage string) bool {
	if a.Status != ApplicationStatusActive {
		return false
	}

	switch a.Stage {
	case ApplicationStageSubmitted:
		return nextStage == ApplicationStageReviewing
	case ApplicationStageReviewing:
		return nextStage == ApplicationStageInterview
	case ApplicationStageInterview:
		return nextStage == ApplicationStageOffer
	case ApplicationStageOffer:
		return nextStage == ApplicationStageHired
	default:
		return false
	}
}

func (a Application) CanReject() bool {
	if a.Status != ApplicationStatusActive {
		return false
	}

	return a.Stage == ApplicationStageSubmitted ||
		a.Stage == ApplicationStageReviewing ||
		a.Stage == ApplicationStageInterview ||
		a.Stage == ApplicationStageOffer
}

func (a Application) CanHire() bool {
	return a.Status == ApplicationStatusActive && a.Stage == ApplicationStageOffer
}
