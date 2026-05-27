package vacancy

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/domain"
	"course_work/internal/platform/cache"
	"course_work/internal/platform/tx"
)

type UseCase interface {
	Create(ctx context.Context, actorUserID uuid.UUID, actorRole string, input CreateInput) (*domain.VacancyDetail, error)
	Update(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input UpdateInput) (*domain.VacancyDetail, error)
	GetRecruiterVacancy(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error)
	ListRecruiterVacancies(ctx context.Context, actorUserID uuid.UUID, actorRole string, input RecruiterListInput) (*ListResult[domain.VacancySummary], error)
	Publish(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error)
	Close(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error)
	Archive(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error)
	ListPublicVacancies(ctx context.Context, input PublicListInput) (*ListResult[domain.VacancySummary], error)
	GetPublicVacancy(ctx context.Context, vacancyID uuid.UUID) (*domain.VacancyDetail, error)
	ListSalaryInsights(ctx context.Context, input SalaryInsightInput) (*ListResult[domain.SalaryInsight], error)
	ListCategoryStats(ctx context.Context) ([]domain.CategoryStat, error)
	GetHomeStats(ctx context.Context) (*domain.HomeStats, error)
}

type Service struct {
	vacancies         domain.VacancyRepository
	recruiterProfiles domain.RecruiterProfileRepository
	txManager         tx.Manager
	cache             cache.Cache
	logger            *zap.Logger
}

type CreateInput struct {
	Title          string
	Department     string
	EmploymentType string
	WorkplaceType  string
	SeniorityLevel string
	City           string
	Country        string
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency string
	Description    string
	Requirements   string
	Benefits       string
}

type UpdateInput struct {
	Title          *string
	Department     *string
	EmploymentType *string
	WorkplaceType  *string
	SeniorityLevel *string
	City           *string
	Country        *string
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency *string
	Description    *string
	Requirements   *string
	Benefits       *string
}

type RecruiterListInput struct {
	Status string
	Sort   string
	Limit  int
	Offset int
}

type PublicListInput struct {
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

type SalaryInsightInput struct {
	Query          string
	Location       string
	SeniorityLevel string
	WorkplaceType  string
	Limit          int
	Offset         int
}

type ListResult[T any] struct {
	Items      []T
	Limit      int
	Offset     int
	NextOffset *int
}

func NewService(
	vacancies domain.VacancyRepository,
	recruiterProfiles domain.RecruiterProfileRepository,
	txManager tx.Manager,
	c cache.Cache,
	logger *zap.Logger,
) *Service {
	return &Service{
		vacancies:         vacancies,
		recruiterProfiles: recruiterProfiles,
		txManager:         txManager,
		cache:             c,
		logger:            logger,
	}
}
