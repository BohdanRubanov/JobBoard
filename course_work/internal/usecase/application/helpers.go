package application

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	notificationusecase "course_work/internal/usecase/notification"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func ensureCandidateActor(actorUserID uuid.UUID, actorRole string) error {
	if actorUserID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	if actorRole != domain.UserRoleCandidate {
		return apperrors.Forbidden("candidate access required")
	}

	return nil
}

func ensureRecruiterActor(actorUserID uuid.UUID, actorRole string) error {
	if actorUserID == uuid.Nil {
		return apperrors.Unauthorized("authentication required")
	}

	if actorRole != domain.UserRoleRecruiter {
		return apperrors.Forbidden("recruiter access required")
	}

	return nil
}

func (s *Service) getRecruiterCompanyID(ctx context.Context, actorUserID uuid.UUID, actorRole string) (uuid.UUID, error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return uuid.Nil, err
	}

	profile, err := s.recruiterProfiles.GetByUserID(ctx, actorUserID)
	if err != nil {
		return uuid.Nil, err
	}

	return profile.CompanyID, nil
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

func normalizeApplicantSort(sort string) string {
	if strings.TrimSpace(sort) == "oldest" {
		return "oldest"
	}

	return "newest"
}

func computeNextOffset(currentOffset int, limit int, actualCount int) *int {
	if actualCount <= limit {
		return nil
	}

	next := currentOffset + limit
	return &next
}

func (s *Service) getOwnedVacancy(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID) (*domain.VacancyDetail, error) {
	detail, err := s.vacancies.GetByIDAndCompanyID(ctx, vacancyID, companyID)
	if err == nil {
		return detail, nil
	}

	if !apperrors.HasCode(err, "not_found") {
		return nil, err
	}

	if _, ownershipErr := s.vacancies.GetByID(ctx, vacancyID); ownershipErr == nil {
		return nil, apperrors.Forbidden("cannot access vacancy from another company")
	} else if apperrors.HasCode(ownershipErr, "not_found") {
		return nil, err
	} else {
		return nil, ownershipErr
	}
}

func (s *Service) getRecruiterApplication(ctx context.Context, applicationID uuid.UUID, companyID uuid.UUID, forUpdate bool) (*domain.ApplicationDetail, error) {
	var (
		detail *domain.ApplicationDetail
		err    error
	)

	if forUpdate {
		detail, err = s.applications.GetByRecruiterCompanyIDForUpdate(ctx, applicationID, companyID)
	} else {
		detail, err = s.applications.GetByRecruiterCompanyID(ctx, applicationID, companyID)
	}

	if err == nil {
		if forUpdate {
			return detail, nil
		}
		return s.enrichApplicationDetail(ctx, detail)
	}

	if !apperrors.HasCode(err, "not_found") {
		return nil, err
	}

	if _, ownershipErr := s.applications.GetByID(ctx, applicationID); ownershipErr == nil {
		return nil, apperrors.Forbidden("cannot access application from another company")
	} else if apperrors.HasCode(ownershipErr, "not_found") {
		return nil, err
	} else {
		return nil, ownershipErr
	}
}

func (s *Service) withCandidateSkills(ctx context.Context, detail *domain.ApplicationDetail) (*domain.ApplicationDetail, error) {
	if detail == nil {
		return nil, nil
	}
	skills, err := s.candidateProfiles.ListSkills(ctx, detail.Application.CandidateUserID)
	if err != nil {
		return nil, err
	}
	detail.Candidate.Skills = skills
	return detail, nil
}

func (s *Service) withInterviews(ctx context.Context, detail *domain.ApplicationDetail) (*domain.ApplicationDetail, error) {
	if detail == nil || s.interviews == nil {
		return detail, nil
	}
	interviews, err := s.interviews.ListByApplicationID(ctx, detail.Application.ID)
	if err != nil {
		return nil, err
	}
	detail.Interviews = interviews
	return detail, nil
}

func (s *Service) enrichApplicationDetail(ctx context.Context, detail *domain.ApplicationDetail) (*domain.ApplicationDetail, error) {
	var err error
	detail, err = s.withCandidateSkills(ctx, detail)
	if err != nil {
		return nil, err
	}
	return s.withInterviews(ctx, detail)
}

func notificationInput(userID uuid.UUID, notificationType string, title string, body string, detail *domain.ApplicationDetail, extra map[string]any) notificationusecase.CreateInput {
	payload := map[string]any{
		"application_id": detail.Application.ID.String(),
		"vacancy_id":     detail.Application.VacancyID.String(),
		"stage":          detail.Application.Stage,
		"status":         detail.Application.Status,
	}
	for key, value := range extra {
		payload[key] = value
	}

	return notificationusecase.CreateInput{
		UserID:  userID,
		Type:    notificationType,
		Title:   title,
		Body:    body,
		Payload: payload,
	}
}
