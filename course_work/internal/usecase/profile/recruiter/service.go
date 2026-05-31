package recruiter

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

type UseCase interface {
	GetMe(ctx context.Context, userID uuid.UUID) (*domain.RecruiterProfile, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.RecruiterProfile, error)
}

type Service struct {
	repo   domain.RecruiterProfileRepository
	logger *zap.Logger
}

type UpdateInput struct {
	FirstName string
	LastName  string
	JobTitle  string
	Phone     string
}

func NewService(repo domain.RecruiterProfileRepository, logger *zap.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*domain.RecruiterProfile, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	return s.repo.GetByUserID(ctx, userID)
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.RecruiterProfile, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	current, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	if firstName == "" || lastName == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"first_name": "ім'я є обов'язковим",
			"last_name":  "прізвище є обов'язковим",
		})
	}

	current.FirstName = firstName
	current.LastName = lastName
	current.JobTitle = strings.TrimSpace(input.JobTitle)
	current.Phone = strings.TrimSpace(input.Phone)

	if err := s.repo.Update(ctx, current); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	s.logger.Info("recruiter profile updated", zap.String("user_id", userID.String()))
	return updated, nil
}
