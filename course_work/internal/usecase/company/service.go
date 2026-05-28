package company

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/cache"
	"course_work/internal/platform/tx"
)

const (
	companyListTTL   = 300 * time.Second
	companyDetailTTL = 600 * time.Second
	companyMeTTL     = 300 * time.Second
)

func companyListKey(input ListInput) string {
	return "jobboard:v1:companies:list:" + cache.HashParams(input)
}

func companyDetailKey(id uuid.UUID) string {
	return "jobboard:v1:companies:detail:" + id.String()
}

func companyMeKey(userID uuid.UUID) string {
	return "jobboard:v1:companies:me:" + userID.String()
}

type UseCase interface {
	GetMe(ctx context.Context, userID uuid.UUID) (*domain.Company, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.Company, error)
	ListPublic(ctx context.Context, input ListInput) (*ListResult, error)
	GetPublic(ctx context.Context, companyID uuid.UUID) (*domain.Company, error)
	SetMyLogoURL(ctx context.Context, userID uuid.UUID, logoURL string) (*domain.Company, error)
	DeleteMyLogo(ctx context.Context, userID uuid.UUID) (*domain.Company, error)
}

type Service struct {
	repo      domain.CompanyRepository
	txManager tx.Manager
	cache     cache.Cache
	logger    *zap.Logger
}

type UpdateInput struct {
	Name        string
	Slug        string
	Description string
	WebsiteURL  string
	Industry    string
	SizeRange   string
	Country     string
	City        string
	LogoURL     *string
}

type ListInput struct {
	Query     string
	Location  string
	Industry  string
	SizeRange string
	Limit     int
	Offset    int
}

type ListResult struct {
	Items      []domain.Company
	Limit      int
	Offset     int
	NextOffset *int
}

func NewService(repo domain.CompanyRepository, txManager tx.Manager, c cache.Cache, logger *zap.Logger) *Service {
	return &Service{
		repo:      repo,
		txManager: txManager,
		cache:     c,
		logger:    logger,
	}
}

func (s *Service) ListPublic(ctx context.Context, input ListInput) (*ListResult, error) {
	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	normalized := ListInput{
		Query:     strings.TrimSpace(input.Query),
		Location:  strings.TrimSpace(input.Location),
		Industry:  strings.TrimSpace(input.Industry),
		SizeRange: strings.TrimSpace(input.SizeRange),
		Limit:     limit,
		Offset:    offset,
	}

	return cache.GetJSON(ctx, s.cache, companyListKey(normalized), companyListTTL, func() (*ListResult, error) {
		return s.fetchPublicCompanies(ctx, normalized)
	})
}

func (s *Service) fetchPublicCompanies(ctx context.Context, input ListInput) (*ListResult, error) {
	items, err := s.repo.ListPublic(ctx, domain.CompanyListParams{
		Query:     input.Query,
		Location:  input.Location,
		Industry:  input.Industry,
		SizeRange: input.SizeRange,
		Limit:     input.Limit + 1,
		Offset:    input.Offset,
	})
	if err != nil {
		return nil, err
	}

	result := &ListResult{Items: items, Limit: input.Limit, Offset: input.Offset}
	if len(items) > input.Limit {
		result.Items = items[:input.Limit]
		next := input.Offset + input.Limit
		result.NextOffset = &next
	}
	return result, nil
}

func (s *Service) GetPublic(ctx context.Context, companyID uuid.UUID) (*domain.Company, error) {
	if companyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор компанії є обов'язковим"})
	}

	return cache.GetJSON(ctx, s.cache, companyDetailKey(companyID), companyDetailTTL, func() (*domain.Company, error) {
		return s.repo.GetByID(ctx, companyID)
	})
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*domain.Company, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	return cache.GetJSON(ctx, s.cache, companyMeKey(userID), companyMeTTL, func() (*domain.Company, error) {
		return s.repo.GetByCreatedByUserID(ctx, userID)
	})
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.Company, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	name := strings.TrimSpace(input.Name)
	slug := strings.TrimSpace(input.Slug)
	if name == "" || slug == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"name": "name is required",
			"slug": "slug is required",
		})
	}

	var updated *domain.Company
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		company, err := s.repo.GetByCreatedByUserID(txCtx, userID)
		if err != nil {
			return err
		}

		company.Name = name
		company.Slug = slug
		company.Description = strings.TrimSpace(input.Description)
		company.WebsiteURL = strings.TrimSpace(input.WebsiteURL)
		company.Industry = strings.TrimSpace(input.Industry)
		company.SizeRange = strings.TrimSpace(input.SizeRange)
		company.Country = strings.TrimSpace(input.Country)
		company.City = strings.TrimSpace(input.City)
		if input.LogoURL != nil {
			company.LogoURL = strings.TrimSpace(*input.LogoURL)
		}

		if err := s.repo.Update(txCtx, company); err != nil {
			return err
		}

		updated = company
		return nil
	}); err != nil {
		return nil, err
	}

	s.invalidateCompanyAndVacancyCache(ctx, updated.ID, userID)
	s.logger.Info("company profile updated", zap.String("user_id", userID.String()), zap.String("company_id", updated.ID.String()))
	return updated, nil
}

func (s *Service) SetMyLogoURL(ctx context.Context, userID uuid.UUID, logoURL string) (*domain.Company, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	company, err := s.repo.GetByCreatedByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	logoURL = strings.TrimSpace(logoURL)
	if err := s.repo.SetLogoURL(ctx, company.ID, logoURL); err != nil {
		return nil, err
	}
	company.LogoURL = logoURL

	s.invalidateCompanyAndVacancyCache(ctx, company.ID, userID)
	s.logger.Info("company logo url set", zap.String("user_id", userID.String()), zap.String("company_id", company.ID.String()))
	return company, nil
}

func (s *Service) DeleteMyLogo(ctx context.Context, userID uuid.UUID) (*domain.Company, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	company, err := s.repo.GetByCreatedByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.SetLogoURL(ctx, company.ID, ""); err != nil {
		return nil, err
	}
	company.LogoURL = ""

	s.invalidateCompanyAndVacancyCache(ctx, company.ID, userID)
	s.logger.Info("company logo removed", zap.String("user_id", userID.String()), zap.String("company_id", company.ID.String()))
	return company, nil
}

func (s *Service) invalidateCompanyCache(ctx context.Context, companyID uuid.UUID) {
	if err := s.cache.Delete(ctx, companyDetailKey(companyID)); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for company %s: %v", companyID, err))
	}
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:companies:list:*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for company list: %v", err))
	}
}

func (s *Service) invalidateCompanyAndVacancyCache(ctx context.Context, companyID uuid.UUID, userID uuid.UUID) {
	s.invalidateCompanyCache(ctx, companyID)
	if err := s.cache.Delete(ctx, companyMeKey(userID)); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for company me %s: %v", userID, err))
	}
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:recruiter:vacancies:list:"+companyID.String()+":*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for recruiter vacancy list: %v", err))
	}
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:vacancies:list:*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for vacancy list: %v", err))
	}
	if err := s.cache.DeleteByPattern(ctx, "jobboard:v1:vacancies:detail:*"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for vacancy detail: %v", err))
	}
	if err := s.cache.Delete(ctx, "jobboard:v1:home:stats"); err != nil {
		s.logger.Warn(fmt.Sprintf("cache invalidation failed for home stats: %v", err))
	}
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
