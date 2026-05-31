package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

type UseCase interface {
	GetOverview(ctx context.Context) (*domain.AdminOverview, error)
	ListUsers(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminUserSummary], error)
	GetUser(ctx context.Context, userID uuid.UUID) (*domain.AdminUserDetail, error)
	BlockUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error
	UnblockUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error
	DeleteUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error
	ListCandidates(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminCandidateSummary], error)
	ListRecruiters(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminRecruiterSummary], error)
	ListCompanies(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminCompanySummary], error)
	GetCompany(ctx context.Context, companyID uuid.UUID) (*domain.AdminCompanyDetail, error)
	DeleteCompany(ctx context.Context, companyID uuid.UUID) error
	ListVacancies(ctx context.Context, params domain.AdminVacancyListParams) (*ListResult[domain.AdminVacancySummary], error)
	PublishVacancy(ctx context.Context, vacancyID uuid.UUID) error
	ArchiveVacancy(ctx context.Context, vacancyID uuid.UUID) error
	UnpublishVacancy(ctx context.Context, vacancyID uuid.UUID) error
	DeleteVacancy(ctx context.Context, vacancyID uuid.UUID) error
	ListApplications(ctx context.Context, params domain.AdminApplicationListParams) (*ListResult[domain.AdminApplicationSummary], error)
	GetApplication(ctx context.Context, appID uuid.UUID) (*domain.AdminApplicationDetail, error)
	GetAnalytics(ctx context.Context) (*domain.AdminAnalytics, error)
}

type ListResult[T any] struct {
	Items      []T
	Total      int
	Limit      int
	Offset     int
	NextOffset *int
}

type Service struct {
	adminRepo   domain.AdminRepository
	adminEmails map[string]struct{}
}

func NewService(adminRepo domain.AdminRepository, adminEmails []string) *Service {
	lowerEmails := make(map[string]struct{}, len(adminEmails))
	for _, email := range adminEmails {
		trimmed := strings.ToLower(strings.TrimSpace(email))
		if trimmed != "" {
			lowerEmails[trimmed] = struct{}{}
		}
	}
	return &Service{adminRepo: adminRepo, adminEmails: lowerEmails}
}

func (s *Service) IsAdmin(email string) bool {
	_, ok := s.adminEmails[strings.ToLower(strings.TrimSpace(email))]
	return ok
}

func (s *Service) GetOverview(ctx context.Context) (*domain.AdminOverview, error) {
	return s.adminRepo.GetOverview(ctx)
}

func (s *Service) ListUsers(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminUserSummary], error) {
	items, total, err := s.adminRepo.ListUsers(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminUserSummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) GetUser(ctx context.Context, userID uuid.UUID) (*domain.AdminUserDetail, error) {
	return s.adminRepo.GetUserDetail(ctx, userID)
}

func (s *Service) BlockUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error {
	if adminUserID == targetUserID {
		return apperrors.BadRequest("admin cannot block themselves")
	}
	return s.adminRepo.BlockUser(ctx, targetUserID)
}

func (s *Service) UnblockUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error {
	if adminUserID == targetUserID {
		return apperrors.BadRequest("admin cannot unblock themselves")
	}
	return s.adminRepo.UnblockUser(ctx, targetUserID)
}

func (s *Service) DeleteUser(ctx context.Context, adminUserID uuid.UUID, targetUserID uuid.UUID) error {
	if adminUserID == targetUserID {
		return apperrors.BadRequest("admin cannot delete themselves")
	}
	return s.adminRepo.DeleteUser(ctx, targetUserID)
}

func (s *Service) ListCandidates(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminCandidateSummary], error) {
	items, total, err := s.adminRepo.ListCandidates(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminCandidateSummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) ListRecruiters(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminRecruiterSummary], error) {
	items, total, err := s.adminRepo.ListRecruiters(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminRecruiterSummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) ListCompanies(ctx context.Context, params domain.AdminListParams) (*ListResult[domain.AdminCompanySummary], error) {
	items, total, err := s.adminRepo.ListCompanies(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminCompanySummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) GetCompany(ctx context.Context, companyID uuid.UUID) (*domain.AdminCompanyDetail, error) {
	return s.adminRepo.GetCompanyDetail(ctx, companyID)
}

func (s *Service) DeleteCompany(ctx context.Context, companyID uuid.UUID) error {
	return s.adminRepo.DeleteCompany(ctx, companyID)
}

func (s *Service) ListVacancies(ctx context.Context, params domain.AdminVacancyListParams) (*ListResult[domain.AdminVacancySummary], error) {
	items, total, err := s.adminRepo.ListVacancies(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminVacancySummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) PublishVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	return s.adminRepo.PublishVacancy(ctx, vacancyID)
}

func (s *Service) ArchiveVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	return s.adminRepo.ArchiveVacancy(ctx, vacancyID)
}

func (s *Service) UnpublishVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	return s.adminRepo.UnpublishVacancy(ctx, vacancyID)
}

func (s *Service) DeleteVacancy(ctx context.Context, vacancyID uuid.UUID) error {
	return s.adminRepo.DeleteVacancy(ctx, vacancyID)
}

func (s *Service) ListApplications(ctx context.Context, params domain.AdminApplicationListParams) (*ListResult[domain.AdminApplicationSummary], error) {
	items, total, err := s.adminRepo.ListApplications(ctx, params)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(params.Limit)
	offset := normalizeOffset(params.Offset)
	return &ListResult[domain.AdminApplicationSummary]{
		Items:      items,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		NextOffset: computeNextOffset(offset, limit, total),
	}, nil
}

func (s *Service) GetApplication(ctx context.Context, appID uuid.UUID) (*domain.AdminApplicationDetail, error) {
	return s.adminRepo.GetApplicationDetail(ctx, appID)
}

func (s *Service) GetAnalytics(ctx context.Context) (*domain.AdminAnalytics, error) {
	return s.adminRepo.GetAnalytics(ctx)
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func normalizeOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

func computeNextOffset(offset, limit, total int) *int {
	next := offset + limit
	if next >= total {
		return nil
	}
	return &next
}
