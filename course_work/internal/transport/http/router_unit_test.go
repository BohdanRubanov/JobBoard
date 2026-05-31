package http

import (
	"context"
	"mime/multipart"
	stdhttp "net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/middleware"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/transport/http/handler"
	companyusecase "course_work/internal/usecase/company"
	vacancyusecase "course_work/internal/usecase/vacancy"
	"course_work/pkg/validate"
)

func TestPublicVacancyRoutesBypassProtectedVacancyMiddleware(t *testing.T) {
	app := newVacancyRouterTestApp(true)

	resp := executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/vacancies?limit=3&sort=newest")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("expected public vacancy list to be accessible with auth context, got %d", resp.StatusCode)
	}

	resp = executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/vacancies/11111111-1111-4111-8111-111111111111")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("expected public vacancy detail to be accessible with auth context, got %d", resp.StatusCode)
	}
}

func TestVacancyCategoriesRouteNeverConfusedWithVacancyID(t *testing.T) {
	app := newVacancyRouterTestApp(false)

	resp := executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/vacancies/categories")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET /api/v1/vacancies/categories: expected 200, got %d", resp.StatusCode)
	}

	resp = executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/vacancy-categories")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET /api/v1/vacancy-categories legacy alias: expected 200, got %d", resp.StatusCode)
	}

	resp = executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/vacancies/11111111-1111-4111-8111-111111111111")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET /api/v1/vacancies/:uuid: expected 200, got %d", resp.StatusCode)
	}
}

func TestProtectedVacancyRoutesRemainProtectedForGuests(t *testing.T) {
	app := newVacancyRouterTestApp(false)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{method: stdhttp.MethodPost, path: "/api/v1/vacancies"},
		{method: stdhttp.MethodPatch, path: "/api/v1/vacancies/11111111-1111-4111-8111-111111111111"},
		{method: stdhttp.MethodPost, path: "/api/v1/vacancies/11111111-1111-4111-8111-111111111111/publish"},
		{method: stdhttp.MethodPost, path: "/api/v1/vacancies/11111111-1111-4111-8111-111111111111/close"},
		{method: stdhttp.MethodPost, path: "/api/v1/vacancies/11111111-1111-4111-8111-111111111111/archive"},
		{method: stdhttp.MethodGet, path: "/api/v1/recruiter/vacancies"},
		{method: stdhttp.MethodGet, path: "/api/v1/recruiter/vacancies/11111111-1111-4111-8111-111111111111"},
	} {
		resp := executeRouterTestRequest(t, app, tc.method, tc.path)
		if resp.StatusCode != stdhttp.StatusUnauthorized {
			t.Fatalf("%s %s: expected guest unauthorized, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func newVacancyRouterTestApp(withClaims bool) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: apperrors.FiberErrorHandler(zap.NewNop()),
	})

	if withClaims {
		app.Use(func(c *fiber.Ctx) error {
			c.Locals(middleware.AuthClaimsContextKey, &platformauth.Claims{
				UserID:    uuid.New(),
				SessionID: uuid.New(),
				Role:      domain.UserRoleRecruiter,
			})
			return c.Next()
		})
	}

	pass := func(c *fiber.Ctx) error {
		return c.Next()
	}
	rateLimits := middleware.RateLimitHandlers{
		Login: pass, Register: pass, ResendVerification: pass, TwoFactorVerify: pass,
		AuthGeneral: pass, Public: pass, FileUpload: pass,
	}

	RegisterRoutes(app, Dependencies{
		VacancyHandler: handler.NewVacancyHandler(routerTestVacancyUseCase{}, validate.New()),
		RateLimits:     rateLimits,
	})

	return app
}

func executeRouterTestRequest(t *testing.T, app *fiber.App, method string, path string) *stdhttp.Response {
	t.Helper()

	req, err := stdhttp.NewRequest(method, path, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	resp, err := app.Test(req, int(time.Second.Milliseconds()))
	if err != nil {
		t.Fatalf("execute request: %v", err)
	}

	t.Cleanup(func() {
		_ = resp.Body.Close()
	})

	return resp
}

type routerTestVacancyUseCase struct{}

func (routerTestVacancyUseCase) Create(context.Context, uuid.UUID, string, vacancyusecase.CreateInput) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) Update(context.Context, uuid.UUID, string, uuid.UUID, vacancyusecase.UpdateInput) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) GetRecruiterVacancy(context.Context, uuid.UUID, string, uuid.UUID) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) ListRecruiterVacancies(context.Context, uuid.UUID, string, vacancyusecase.RecruiterListInput) (*vacancyusecase.ListResult[domain.VacancySummary], error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) Publish(context.Context, uuid.UUID, string, uuid.UUID) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) Close(context.Context, uuid.UUID, string, uuid.UUID) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) Archive(context.Context, uuid.UUID, string, uuid.UUID) (*domain.VacancyDetail, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestVacancyUseCase) ListPublicVacancies(context.Context, vacancyusecase.PublicListInput) (*vacancyusecase.ListResult[domain.VacancySummary], error) {
	return &vacancyusecase.ListResult[domain.VacancySummary]{
		Items:  []domain.VacancySummary{},
		Limit:  3,
		Offset: 0,
	}, nil
}

func (routerTestVacancyUseCase) ListSalaryInsights(context.Context, vacancyusecase.SalaryInsightInput) (*vacancyusecase.ListResult[domain.SalaryInsight], error) {
	return &vacancyusecase.ListResult[domain.SalaryInsight]{
		Items:  []domain.SalaryInsight{},
		Limit:  20,
		Offset: 0,
	}, nil
}

func (routerTestVacancyUseCase) ListCategoryStats(context.Context) ([]domain.CategoryStat, error) {
	return []domain.CategoryStat{}, nil
}

func (routerTestVacancyUseCase) GetHomeStats(context.Context) (*domain.HomeStats, error) {
	return &domain.HomeStats{
		PublishedRoles:   0,
		CompaniesHiring:  0,
		SalaryBenchmarks: 0,
	}, nil
}

func (routerTestVacancyUseCase) GetPublicVacancy(context.Context, uuid.UUID) (*domain.VacancyDetail, error) {
	companyID := uuid.New()
	return &domain.VacancyDetail{
		Vacancy: domain.Vacancy{
			ID:              uuid.MustParse("11111111-1111-4111-8111-111111111111"),
			CompanyID:       companyID,
			CreatedByUserID: uuid.New(),
			Title:           "Public vacancy",
			Slug:            "public-vacancy",
			Status:          domain.VacancyStatusPublished,
		},
		Company: domain.VacancyCompanySummary{
			ID:   companyID,
			Name: "Public Company",
			Slug: "public-company",
		},
	}, nil
}

func TestPublicCompanyRoutesAccessibleWithoutAuth(t *testing.T) {
	app := newCompanyRouterTestApp(false)

	resp := executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/companies")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("expected public company list to be accessible without auth, got %d", resp.StatusCode)
	}

	resp = executeRouterTestRequest(t, app, stdhttp.MethodGet, "/api/v1/companies/aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("expected public company detail to be accessible without auth, got %d", resp.StatusCode)
	}
}

func TestProtectedCompanyMeRoutesRequireAuth(t *testing.T) {
	app := newCompanyRouterTestApp(false)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{method: stdhttp.MethodGet, path: "/api/v1/companies/me"},
		{method: stdhttp.MethodPut, path: "/api/v1/companies/me"},
		{method: stdhttp.MethodPost, path: "/api/v1/companies/me/logo"},
		{method: stdhttp.MethodDelete, path: "/api/v1/companies/me/logo"},
	} {
		resp := executeRouterTestRequest(t, app, tc.method, tc.path)
		if resp.StatusCode != stdhttp.StatusUnauthorized {
			t.Fatalf("%s %s: expected guest unauthorized, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func newCompanyRouterTestApp(withClaims bool) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: apperrors.FiberErrorHandler(zap.NewNop()),
	})

	if withClaims {
		app.Use(func(c *fiber.Ctx) error {
			c.Locals(middleware.AuthClaimsContextKey, &platformauth.Claims{
				UserID:    uuid.New(),
				SessionID: uuid.New(),
				Role:      domain.UserRoleRecruiter,
			})
			return c.Next()
		})
	}

	pass := func(c *fiber.Ctx) error { return c.Next() }
	rateLimits := middleware.RateLimitHandlers{
		Login: pass, Register: pass, ResendVerification: pass, TwoFactorVerify: pass,
		AuthGeneral: pass, Public: pass, FileUpload: pass,
	}

	RegisterRoutes(app, Dependencies{
		CompanyHandler: handler.NewCompanyHandler(routerTestCompanyUseCase{}, routerTestFileUseCase{}, validate.New()),
		RateLimits:     rateLimits,
	})

	return app
}

type routerTestCompanyUseCase struct{}

func (routerTestCompanyUseCase) GetMe(_ context.Context, _ uuid.UUID) (*domain.Company, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestCompanyUseCase) UpdateMe(_ context.Context, _ uuid.UUID, _ companyusecase.UpdateInput) (*domain.Company, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestCompanyUseCase) ListPublic(_ context.Context, _ companyusecase.ListInput) (*companyusecase.ListResult, error) {
	return &companyusecase.ListResult{Items: []domain.Company{}, Limit: 20, Offset: 0}, nil
}

func (routerTestCompanyUseCase) GetPublic(_ context.Context, _ uuid.UUID) (*domain.Company, error) {
	return &domain.Company{
		ID:   uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Name: "Router Test Co",
		Slug: "router-test-co",
	}, nil
}

func (routerTestCompanyUseCase) SetMyLogoURL(_ context.Context, _ uuid.UUID, _ string) (*domain.Company, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestCompanyUseCase) DeleteMyLogo(_ context.Context, _ uuid.UUID) (*domain.Company, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

type routerTestFileUseCase struct{}

func (routerTestFileUseCase) UploadResume(_ context.Context, _ uuid.UUID, _ string, _ *multipart.FileHeader) (*domain.File, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) UploadAvatar(_ context.Context, _ uuid.UUID, _ *multipart.FileHeader) (*domain.File, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) DeleteAvatar(_ context.Context, _ uuid.UUID) error {
	return apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) GetDownload(_ context.Context, _ uuid.UUID, _ string, _ uuid.UUID) (*domain.File, error) {
	return nil, apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) UploadCompanyLogoFile(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ *multipart.FileHeader) (string, error) {
	return "", apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) GetAvatarPath(_ string) (string, error) {
	return "", apperrors.NotImplemented("not implemented in router test")
}

func (routerTestFileUseCase) GetCompanyLogoPath(_ string) (string, error) {
	return "", apperrors.NotImplemented("not implemented in router test")
}
