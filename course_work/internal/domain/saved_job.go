package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SavedJob struct {
	CandidateUserID uuid.UUID
	VacancyID       uuid.UUID
	CreatedAt       time.Time
}

type SavedJobSummary struct {
	SavedJob SavedJob
	Vacancy  VacancySummary
}

type SavedJobListParams struct {
	CandidateUserID uuid.UUID
	Limit           int
	Offset          int
}

type SavedJobRepository interface {
	Create(ctx context.Context, savedJob *SavedJob) error
	Delete(ctx context.Context, candidateUserID uuid.UUID, vacancyID uuid.UUID) error
	ListByCandidateID(ctx context.Context, params SavedJobListParams) ([]SavedJobSummary, error)
}
