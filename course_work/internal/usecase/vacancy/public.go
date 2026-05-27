package vacancy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/cache"
)

const (
	vacancyListTTL   = 60 * time.Second
	vacancyDetailTTL = 300 * time.Second
	salaryTTL        = 600 * time.Second
	categoryStatsTTL = 120 * time.Second
	homeStatsTTL     = 120 * time.Second
)

func vacancyListKey(input PublicListInput) string {
	return "jobboard:v1:vacancies:list:" + cache.HashParams(input)
}

func categoryStatsKey() string {
	return "jobboard:v1:vacancies:categories"
}

func vacancyDetailKey(id uuid.UUID) string {
	return "jobboard:v1:vacancies:detail:" + id.String()
}

func salaryKey(input SalaryInsightInput) string {
	return "jobboard:v1:salaries:" + cache.HashParams(input)
}

func (s *Service) ListPublicVacancies(ctx context.Context, input PublicListInput) (*ListResult[domain.VacancySummary], error) {
	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)
	sort := normalizePublicSort(input.Sort, input.Query)

	if err := validateSalaryRange(input.SalaryMin, input.SalaryMax); err != nil {
		return nil, err
	}

	normalized := PublicListInput{
		Query:          strings.TrimSpace(input.Query),
		City:           strings.TrimSpace(input.City),
		Country:        strings.TrimSpace(input.Country),
		EmploymentType: normalizeVacancyEnum(input.EmploymentType),
		WorkplaceType:  normalizeVacancyEnum(input.WorkplaceType),
		SeniorityLevel: normalizeVacancyEnum(input.SeniorityLevel),
		SalaryMin:      input.SalaryMin,
		SalaryMax:      input.SalaryMax,
		CompanyID:      input.CompanyID,
		Category:       domain.NormalizeVacancyCategory(input.Category),
		Sort:           sort,
		Limit:          limit,
		Offset:         offset,
	}

	return cache.GetJSON(ctx, s.cache, vacancyListKey(normalized), vacancyListTTL, func() (*ListResult[domain.VacancySummary], error) {
		return s.fetchPublicVacancies(ctx, normalized)
	})
}

func (s *Service) fetchPublicVacancies(ctx context.Context, input PublicListInput) (*ListResult[domain.VacancySummary], error) {
	params := domain.PublicVacancyListParams{
		Query:          input.Query,
		City:           input.City,
		Country:        input.Country,
		EmploymentType: input.EmploymentType,
		WorkplaceType:  input.WorkplaceType,
		SeniorityLevel: input.SeniorityLevel,
		SalaryMin:      input.SalaryMin,
		SalaryMax:      input.SalaryMax,
		CompanyID:      input.CompanyID,
		Category:       input.Category,
		Sort:           input.Sort,
		Limit:          input.Limit + 1,
		Offset:         input.Offset,
	}

	items, err := s.vacancies.ListPublic(ctx, params)
	if err != nil {
		return nil, err
	}

	result := &ListResult[domain.VacancySummary]{
		Items:  items,
		Limit:  input.Limit,
		Offset: input.Offset,
	}

	if len(items) > input.Limit {
		result.Items = items[:input.Limit]
		result.NextOffset = computeNextOffset(input.Offset, input.Limit, len(items))
	}

	return result, nil
}

func (s *Service) GetPublicVacancy(ctx context.Context, vacancyID uuid.UUID) (*domain.VacancyDetail, error) {
	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	return cache.GetJSON(ctx, s.cache, vacancyDetailKey(vacancyID), vacancyDetailTTL, func() (*domain.VacancyDetail, error) {
		return s.vacancies.GetPublishedByID(ctx, vacancyID)
	})
}

func (s *Service) ListSalaryInsights(ctx context.Context, input SalaryInsightInput) (*ListResult[domain.SalaryInsight], error) {
	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	normalized := SalaryInsightInput{
		Query:          strings.TrimSpace(input.Query),
		Location:       strings.TrimSpace(input.Location),
		SeniorityLevel: normalizeVacancyEnum(input.SeniorityLevel),
		WorkplaceType:  normalizeVacancyEnum(input.WorkplaceType),
		Limit:          limit,
		Offset:         offset,
	}

	return cache.GetJSON(ctx, s.cache, salaryKey(normalized), salaryTTL, func() (*ListResult[domain.SalaryInsight], error) {
		return s.fetchSalaryInsights(ctx, normalized)
	})
}

func (s *Service) fetchSalaryInsights(ctx context.Context, input SalaryInsightInput) (*ListResult[domain.SalaryInsight], error) {
	items, err := s.vacancies.ListSalaryInsights(ctx, domain.SalaryInsightParams{
		Query:          input.Query,
		Location:       input.Location,
		SeniorityLevel: input.SeniorityLevel,
		WorkplaceType:  input.WorkplaceType,
		Limit:          input.Limit + 1,
		Offset:         input.Offset,
	})
	if err != nil {
		return nil, err
	}
	result := &ListResult[domain.SalaryInsight]{Items: items, Limit: input.Limit, Offset: input.Offset}
	if len(items) > input.Limit {
		result.Items = items[:input.Limit]
		result.NextOffset = computeNextOffset(input.Offset, input.Limit, len(items))
	}
	return result, nil
}

func (s *Service) ListCategoryStats(ctx context.Context) ([]domain.CategoryStat, error) {
	return cache.GetJSON(ctx, s.cache, categoryStatsKey(), categoryStatsTTL, func() ([]domain.CategoryStat, error) {
		return s.vacancies.ListCategoryStats(ctx)
	})
}

func homeStatsKey() string {
	return "jobboard:v1:home:stats"
}

func (s *Service) GetHomeStats(ctx context.Context) (*domain.HomeStats, error) {
	return cache.GetJSON(ctx, s.cache, homeStatsKey(), homeStatsTTL, func() (*domain.HomeStats, error) {
		return s.vacancies.GetHomeStats(ctx)
	})
}

func (s *Service) invalidatePublicVacancyCache(ctx context.Context) {
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:vacancies:*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for vacancies: %v", err))
	}
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:salaries:*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for salaries: %v", err))
	}
	if err := s.cache.Delete(ctx, homeStatsKey()); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for home stats: %v", err))
	}
}

func (s *Service) invalidateRecruiterVacancyCache(ctx context.Context, companyID uuid.UUID) {
	pattern := "jobboard:v1:recruiter:vacancies:list:" + companyID.String() + ":*"
	if err := s.cache.DeleteByPattern(ctx, pattern); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for recruiter vacancies: %v", err))
	}
}

func (s *Service) invalidateVacancyDetail(ctx context.Context, vacancyID uuid.UUID) {
	if err := s.cache.Delete(ctx, vacancyDetailKey(vacancyID)); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for vacancy %s: %v", vacancyID, err))
	}
}
