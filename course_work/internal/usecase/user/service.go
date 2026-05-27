package user

import (
	"context"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

type UseCase interface {
	GetMe(ctx context.Context, userID uuid.UUID) (*domain.User, error)
}

type Service struct {
	users domain.UserRepository
}

func NewService(users domain.UserRepository) *Service {
	return &Service{users: users}
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("authentication required")
	}

	return s.users.GetByID(ctx, userID)
}
