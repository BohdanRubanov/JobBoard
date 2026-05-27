package vacancy

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/cache"
)

const recruiterVacancyListTTL = 60 * time.Second

func recruiterVacancyListKey(companyID uuid.UUID, input RecruiterListInput) string {
	return "jobboard:v1:recruiter:vacancies:list:" + companyID.String() + ":" + cache.HashParams(input)
}

func (s *Service) Create(ctx context.Context, actorUserID uuid.UUID, actorRole string, input CreateInput) (*domain.VacancyDetail, error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if err := validateCreateInput(input); err != nil {
		return nil, err
	}

	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	vacancy := &domain.Vacancy{
		CompanyID:       companyID,
		CreatedByUserID: actorUserID,
		Title:           normalizeVacancyString(input.Title),
		Department:      normalizeVacancyString(input.Department),
		EmploymentType:  normalizeVacancyEnum(input.EmploymentType),
		WorkplaceType:   normalizeVacancyEnum(input.WorkplaceType),
		SeniorityLevel:  normalizeVacancyEnum(input.SeniorityLevel),
		City:            normalizeVacancyString(input.City),
		Country:         normalizeVacancyString(input.Country),
		SalaryMin:       input.SalaryMin,
		SalaryMax:       input.SalaryMax,
		SalaryCurrency:  normalizeCurrency(input.SalaryCurrency),
		Description:     strings.TrimSpace(input.Description),
		Requirements:    strings.TrimSpace(input.Requirements),
		Benefits:        strings.TrimSpace(input.Benefits),
		Status:          domain.VacancyStatusDraft,
	}

	vacancy.Slug, err = s.generateUniqueVacancySlug(ctx, vacancy.Title)
	if err != nil {
		return nil, err
	}

	if err := s.vacancies.Create(ctx, vacancy); err != nil {
		return nil, err
	}

	created, err := s.vacancies.GetByIDAndCompanyID(ctx, vacancy.ID, companyID)
	if err != nil {
		return nil, err
	}

	s.logger.Info("vacancy created",
		zap.String("user_id", actorUserID.String()),
		zap.String("vacancy_id", vacancy.ID.String()),
		zap.String("company_id", companyID.String()),
	)

	s.invalidateRecruiterVacancyCache(ctx, companyID)
	return created, nil
}

func (s *Service) Update(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input UpdateInput) (*domain.VacancyDetail, error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	var updated *domain.VacancyDetail
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.getOwnedVacancy(txCtx, vacancyID, companyID, true)
		if err != nil {
			return err
		}

		if !current.Vacancy.CanBeEdited() {
			return apperrors.Conflict("вакансію не можна редагувати в поточному статусі")
		}

		applyUpdate(&current.Vacancy, input)

		if err := validateSalaryRange(current.Vacancy.SalaryMin, current.Vacancy.SalaryMax); err != nil {
			return err
		}

		if err := s.vacancies.Update(txCtx, &current.Vacancy); err != nil {
			return err
		}

		updated, err = s.vacancies.GetByIDAndCompanyID(txCtx, vacancyID, companyID)
		return err
	}); err != nil {
		return nil, err
	}

	s.logger.Info("vacancy updated",
		zap.String("user_id", actorUserID.String()),
		zap.String("vacancy_id", vacancyID.String()),
	)

	s.invalidateVacancyDetail(ctx, vacancyID)
	s.invalidatePublicVacancyCache(ctx)
	s.invalidateRecruiterVacancyCache(ctx, companyID)
	return updated, nil
}

func (s *Service) GetRecruiterVacancy(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	return s.getOwnedVacancy(ctx, vacancyID, companyID, false)
}

func (s *Service) ListRecruiterVacancies(ctx context.Context, actorUserID uuid.UUID, actorRole string, input RecruiterListInput) (*ListResult[domain.VacancySummary], error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)
	sort := normalizeRecruiterSort(input.Sort)

	normalized := RecruiterListInput{
		Status: strings.TrimSpace(input.Status),
		Sort:   sort,
		Limit:  limit,
		Offset: offset,
	}

	return cache.GetJSON(ctx, s.cache, recruiterVacancyListKey(companyID, normalized), recruiterVacancyListTTL, func() (*ListResult[domain.VacancySummary], error) {
		params := domain.RecruiterVacancyListParams{
			CompanyID: companyID,
			Status:    normalized.Status,
			Sort:      normalized.Sort,
			Limit:     limit + 1,
			Offset:    offset,
		}

		items, err := s.vacancies.ListByCompanyID(ctx, params)
		if err != nil {
			return nil, err
		}

		result := &ListResult[domain.VacancySummary]{
			Items:  items,
			Limit:  limit,
			Offset: offset,
		}

		if len(items) > limit {
			result.Items = items[:limit]
			result.NextOffset = computeNextOffset(offset, limit, len(items))
		}

		return result, nil
	})
}

func (s *Service) Publish(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	return s.transitionVacancy(ctx, actorUserID, actorRole, vacancyID, "publish")
}

func (s *Service) Close(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	return s.transitionVacancy(ctx, actorUserID, actorRole, vacancyID, "close")
}

func (s *Service) Archive(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	return s.transitionVacancy(ctx, actorUserID, actorRole, vacancyID, "archive")
}

func (s *Service) transitionVacancy(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, action string) (*domain.VacancyDetail, error) {
	if err := ensureRecruiterActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var result *domain.VacancyDetail
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.getOwnedVacancy(txCtx, vacancyID, companyID, true)
		if err != nil {
			return err
		}

		switch action {
		case "publish":
			if !current.Vacancy.CanBePublished() {
				return apperrors.Conflict("вакансію не можна опублікувати в поточному статусі")
			}
			if err := validatePublishable(current.Vacancy); err != nil {
				return err
			}
			current.Vacancy.Status = domain.VacancyStatusPublished
			current.Vacancy.PublishedAt = &now
			current.Vacancy.ClosedAt = nil
		case "close":
			if !current.Vacancy.CanBeClosed() {
				return apperrors.Conflict("вакансію не можна закрити в поточному статусі")
			}
			current.Vacancy.Status = domain.VacancyStatusClosed
			current.Vacancy.ClosedAt = &now
		case "archive":
			if !current.Vacancy.CanBeArchived() {
				return apperrors.Conflict("вакансію не можна архівувати в поточному статусі")
			}
			current.Vacancy.Status = domain.VacancyStatusArchived
		default:
			return apperrors.Internal("unsupported vacancy transition")
		}

		if err := s.vacancies.Update(txCtx, &current.Vacancy); err != nil {
			return err
		}

		result, err = s.vacancies.GetByIDAndCompanyID(txCtx, vacancyID, companyID)
		return err
	}); err != nil {
		return nil, err
	}

	s.invalidateVacancyDetail(ctx, vacancyID)
	s.invalidatePublicVacancyCache(ctx)
	s.invalidateRecruiterVacancyCache(ctx, companyID)
	s.logger.Info("vacancy status changed",
		zap.String("user_id", actorUserID.String()),
		zap.String("vacancy_id", vacancyID.String()),
		zap.String("action", action),
	)
	if action == "publish" {
		s.logger.Info("audit vacancy published",
			zap.String("action", "vacancy_published"),
			zap.String("result", "success"),
			zap.String("user_id", actorUserID.String()),
			zap.String("vacancy_id", vacancyID.String()),
			zap.String("company_id", companyID.String()),
		)
	}

	return result, nil
}

func applyUpdate(vacancy *domain.Vacancy, input UpdateInput) {
	if input.Title != nil {
		vacancy.Title = normalizeVacancyString(*input.Title)
	}

	if input.Department != nil {
		vacancy.Department = normalizeVacancyString(*input.Department)
	}

	if input.EmploymentType != nil {
		vacancy.EmploymentType = normalizeVacancyEnum(*input.EmploymentType)
	}

	if input.WorkplaceType != nil {
		vacancy.WorkplaceType = normalizeVacancyEnum(*input.WorkplaceType)
	}

	if input.SeniorityLevel != nil {
		vacancy.SeniorityLevel = normalizeVacancyEnum(*input.SeniorityLevel)
	}

	if input.City != nil {
		vacancy.City = normalizeVacancyString(*input.City)
	}

	if input.Country != nil {
		vacancy.Country = normalizeVacancyString(*input.Country)
	}

	if input.SalaryMin != nil {
		vacancy.SalaryMin = input.SalaryMin
	}

	if input.SalaryMax != nil {
		vacancy.SalaryMax = input.SalaryMax
	}

	if input.SalaryCurrency != nil {
		vacancy.SalaryCurrency = normalizeCurrency(*input.SalaryCurrency)
	}

	if input.Description != nil {
		vacancy.Description = strings.TrimSpace(*input.Description)
	}

	if input.Requirements != nil {
		vacancy.Requirements = strings.TrimSpace(*input.Requirements)
	}

	if input.Benefits != nil {
		vacancy.Benefits = strings.TrimSpace(*input.Benefits)
	}
}
