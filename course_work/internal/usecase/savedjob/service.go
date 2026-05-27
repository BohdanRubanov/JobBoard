package savedjob

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type UseCase interface {
	Save(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.SavedJobSummary, error)
	Unsave(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) error
	List(ctx context.Context, actorUserID uuid.UUID, actorRole string, input ListInput) (*ListResult[domain.SavedJobSummary], error)
}

type Service struct {
	savedJobs domain.SavedJobRepository
	vacancies domain.VacancyRepository
	logger    *zap.Logger
}

type ListInput struct {
	Limit  int
	Offset int
}

type ListResult[T any] struct {
	Items      []T
	Limit      int
	Offset     int
	NextOffset *int
}

func NewService(savedJobs domain.SavedJobRepository, vacancies domain.VacancyRepository, logger *zap.Logger) *Service {
	return &Service{
		savedJobs: savedJobs,
		vacancies: vacancies,
		logger:    logger,
	}
}

func (s *Service) Save(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.SavedJobSummary, error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"vacancy_id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	if _, err := s.vacancies.GetPublishedByID(ctx, vacancyID); err != nil {
		return nil, err
	}

	saved := &domain.SavedJob{
		CandidateUserID: actorUserID,
		VacancyID:       vacancyID,
	}
	if err := s.savedJobs.Create(ctx, saved); err != nil {
		return nil, err
	}

	items, err := s.savedJobs.ListByCandidateID(ctx, domain.SavedJobListParams{
		CandidateUserID: actorUserID,
		Limit:           1,
		Offset:          0,
	})
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.SavedJob.VacancyID == vacancyID {
			s.logger.Info("job saved",
				zap.String("user_id", actorUserID.String()),
				zap.String("vacancy_id", vacancyID.String()),
			)
			return &item, nil
		}
	}

	return nil, apperrors.NotFound("збережену вакансію не знайдено")
}

func (s *Service) Unsave(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) error {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return err
	}

	if vacancyID == uuid.Nil {
		return apperrors.Validation("некоректний запит", map[string]string{
			"vacancy_id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	if err := s.savedJobs.Delete(ctx, actorUserID, vacancyID); err != nil {
		return err
	}

	s.logger.Info("job unsaved",
		zap.String("user_id", actorUserID.String()),
		zap.String("vacancy_id", vacancyID.String()),
	)

	return nil
}

func (s *Service) List(ctx context.Context, actorUserID uuid.UUID, actorRole string, input ListInput) (*ListResult[domain.SavedJobSummary], error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	items, err := s.savedJobs.ListByCandidateID(ctx, domain.SavedJobListParams{
		CandidateUserID: actorUserID,
		Limit:           limit + 1,
		Offset:          offset,
	})
	if err != nil {
		return nil, err
	}

	result := &ListResult[domain.SavedJobSummary]{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}
	if len(items) > limit {
		result.Items = items[:limit]
		next := offset + limit
		result.NextOffset = &next
	}

	return result, nil
}

func ensureCandidateActor(actorUserID uuid.UUID, actorRole string) error {
	if actorUserID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if actorRole != domain.UserRoleCandidate {
		return apperrors.Forbidden("потрібен доступ кандидата")
	}

	return nil
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}

	if limit > maxListLimit {
		return maxListLimit
	}

	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}

	return offset
}
