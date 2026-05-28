package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/domain"
	"course_work/internal/platform/tx"
	notificationusecase "course_work/internal/usecase/notification"
)

type UseCase interface {
	Apply(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input ApplyInput) (*domain.ApplicationDetail, error)
	ListMyApplications(ctx context.Context, actorUserID uuid.UUID, actorRole string, input CandidateListInput) (*ListResult[domain.CandidateApplicationSummary], error)
	GetMyApplication(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error)
	Withdraw(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error)
	ListApplicants(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input ApplicantListInput) (*ListResult[domain.ApplicantSummary], error)
	GetRecruiterApplication(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error)
	ChangeStage(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID, nextStage string) (*domain.ApplicationDetail, error)
	Reject(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error)
	Hire(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error)
	ScheduleInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID, input InterviewInput) (*domain.Interview, error)
	ListInterviews(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) ([]domain.Interview, error)
	UpdateInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, interviewID uuid.UUID, input UpdateInterviewInput) (*domain.Interview, error)
	CancelInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, interviewID uuid.UUID) (*domain.Interview, error)
	ExportApplicantsCSV(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) ([]byte, string, error)
}

type Service struct {
	applications      domain.ApplicationRepository
	interviews        domain.InterviewRepository
	vacancies         domain.VacancyRepository
	candidateProfiles domain.CandidateProfileRepository
	recruiterProfiles domain.RecruiterProfileRepository
	users             domain.UserRepository
	notifications     notificationusecase.Creator
	emailSender       EmailSender
	txManager         tx.Manager
	logger            *zap.Logger
}

type ApplyInput struct {
	ResumeFileID *uuid.UUID
	CoverLetter  string
}

type CandidateListInput struct {
	Status string
	Stage  string
	Limit  int
	Offset int
}

type ApplicantListInput struct {
	Query  string
	Stage  string
	Status string
	Sort   string
	Limit  int
	Offset int
}

type InterviewInput struct {
	ScheduledAt     time.Time
	DurationMinutes int
	Location        string
	MeetingURL      string
	Notes           string
}

type UpdateInterviewInput struct {
	ScheduledAt     *time.Time
	DurationMinutes *int
	Location        *string
	MeetingURL      *string
	Notes           *string
	Status          *string
}

type ListResult[T any] struct {
	Items      []T
	Limit      int
	Offset     int
	NextOffset *int
}

type EmailSender interface {
	SendApplicationSubmitted(ctx context.Context, user domain.User, application domain.ApplicationDetail) error
	SendApplicationStageChanged(ctx context.Context, user domain.User, application domain.ApplicationDetail) error
	SendApplicationRejected(ctx context.Context, user domain.User, application domain.ApplicationDetail) error
	SendApplicationHired(ctx context.Context, user domain.User, application domain.ApplicationDetail) error
	SendInterviewScheduled(ctx context.Context, user domain.User, application domain.ApplicationDetail, interview domain.Interview) error
}

func NewService(
	applications domain.ApplicationRepository,
	interviews domain.InterviewRepository,
	vacancies domain.VacancyRepository,
	candidateProfiles domain.CandidateProfileRepository,
	recruiterProfiles domain.RecruiterProfileRepository,
	users domain.UserRepository,
	notifications notificationusecase.Creator,
	emailSender EmailSender,
	txManager tx.Manager,
	logger *zap.Logger,
) *Service {
	return &Service{
		applications:      applications,
		interviews:        interviews,
		vacancies:         vacancies,
		candidateProfiles: candidateProfiles,
		recruiterProfiles: recruiterProfiles,
		users:             users,
		notifications:     notifications,
		emailSender:       emailSender,
		txManager:         txManager,
		logger:            logger,
	}
}
