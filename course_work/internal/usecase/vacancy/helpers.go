package vacancy

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/pkg/slug"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func ensureRecruiterActor(actorUserID uuid.UUID, actorRole string) error {
	if actorUserID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if actorRole != domain.UserRoleRecruiter {
		return apperrors.Forbidden("потрібен доступ рекрутера")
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

func normalizeRecruiterSort(sort string) string {
	switch strings.TrimSpace(sort) {
	case "updated_desc", "published_desc":
		return strings.TrimSpace(sort)
	default:
		return "newest"
	}
}

func normalizePublicSort(sort string, query string) string {
	sort = strings.TrimSpace(sort)
	if sort == "relevance" && strings.TrimSpace(query) == "" {
		return "newest"
	}

	switch sort {
	case "salary_asc", "salary_desc", "relevance":
		return sort
	default:
		return "newest"
	}
}

func normalizeVacancyString(value string) string {
	return strings.TrimSpace(value)
}

func normalizeVacancyEnum(value string) string {
	return strings.TrimSpace(strings.ToLower(value))
}

func normalizeCurrency(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func validateSalaryRange(min *int, max *int) error {
	details := make(map[string]string)

	if min != nil && *min < 0 {
		details["salary_min"] = "salary min must be non-negative"
	}

	if max != nil && *max < 0 {
		details["salary_max"] = "salary max must be non-negative"
	}

	if min != nil && max != nil && *min > *max {
		details["salary_max"] = "salary max must be greater than or equal to salary min"
	}

	if len(details) > 0 {
		return apperrors.Validation("некоректний запит", details)
	}

	return nil
}

func validateCreateInput(input CreateInput) error {
	details := make(map[string]string)

	if strings.TrimSpace(input.Title) == "" {
		details["title"] = "назва є обов'язковою"
	}

	if err := validateSalaryRange(input.SalaryMin, input.SalaryMax); err != nil {
		return err
	}

	if len(details) > 0 {
		return apperrors.Validation("некоректний запит", details)
	}

	return nil
}

func validatePublishable(vacancy domain.Vacancy) error {
	if details := vacancy.PublishValidationErrors(); len(details) > 0 {
		return apperrors.Validation("vacancy cannot be published", details)
	}

	return nil
}

func (s *Service) generateUniqueVacancySlug(ctx context.Context, title string) (string, error) {
	base := slug.Make(title)
	if base == "" {
		base = "vacancy"
	}

	candidate := base
	for attempt := 0; attempt < 5; attempt++ {
		exists, err := s.vacancies.ExistsBySlug(ctx, candidate)
		if err != nil {
			return "", fmt.Errorf("check vacancy slug: %w", err)
		}

		if !exists {
			return candidate, nil
		}

		candidate = fmt.Sprintf("%s-%s", base, uuid.NewString()[:8])
	}

	return "", apperrors.Conflict("could not generate unique vacancy slug")
}

func computeNextOffset(currentOffset int, limit int, actualCount int) *int {
	if actualCount <= limit {
		return nil
	}

	next := currentOffset + limit
	return &next
}

func (s *Service) getOwnedVacancy(ctx context.Context, vacancyID uuid.UUID, companyID uuid.UUID, forUpdate bool) (*domain.VacancyDetail, error) {
	var (
		detail *domain.VacancyDetail
		err    error
	)

	if forUpdate {
		detail, err = s.vacancies.GetByIDAndCompanyIDForUpdate(ctx, vacancyID, companyID)
	} else {
		detail, err = s.vacancies.GetByIDAndCompanyID(ctx, vacancyID, companyID)
	}

	if err == nil {
		return detail, nil
	}

	if !apperrors.HasCode(err, "not_found") {
		return nil, err
	}

	if _, ownershipErr := s.vacancies.GetByID(ctx, vacancyID); ownershipErr == nil {
		return nil, apperrors.Forbidden("cannot manage vacancy from another company")
	} else if apperrors.HasCode(ownershipErr, "not_found") {
		return nil, err
	} else {
		return nil, ownershipErr
	}
}
