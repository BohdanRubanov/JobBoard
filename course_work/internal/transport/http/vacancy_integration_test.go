package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"course_work/internal/testutil"
	"course_work/internal/transport/http/dto"
)

func TestVacancyRecruiterCRUDAndTransitions(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "recruiter@example.com", "Password123!", "Acme Inc")
	token := recruiter.Tokens.AccessToken

	status, created := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		token,
		map[string]any{
			"title": "Backend Engineer",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected create status: %d error=%+v", status, created.Error)
	}
	if created.Data.Status != "draft" {
		t.Fatalf("expected draft status, got %s", created.Data.Status)
	}
	if created.Data.Slug == "" {
		t.Fatal("expected generated vacancy slug")
	}

	status, updated := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPatch,
		"/api/v1/vacancies/"+created.Data.ID,
		token,
		map[string]any{
			"description":     "Build scalable Go services",
			"employment_type": "full_time",
			"workplace_type":  "hybrid",
			"seniority_level": "senior",
			"city":            "Kyiv",
			"country":         "Ukraine",
			"salary_min":      2500,
			"salary_max":      4000,
			"salary_currency": "usd",
			"benefits":        "Health insurance",
			"requirements":    "5+ years of Go experience\nStrong system design skills\nExperience with PostgreSQL",
		},
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected update status: %d error=%+v", status, updated.Error)
	}
	if updated.Data.SalaryCurrency != "USD" {
		t.Fatalf("expected uppercase currency, got %s", updated.Data.SalaryCurrency)
	}

	status, published := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+created.Data.ID+"/publish",
		token,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected publish status: %d error=%+v", status, published.Error)
	}
	if published.Data.Status != "published" || published.Data.PublishedAt == nil {
		t.Fatalf("expected published vacancy, got status=%s published_at=%v", published.Data.Status, published.Data.PublishedAt)
	}

	status, closed := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+created.Data.ID+"/close",
		token,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected close status: %d error=%+v", status, closed.Error)
	}
	if closed.Data.Status != "closed" || closed.Data.ClosedAt == nil {
		t.Fatalf("expected closed vacancy, got status=%s closed_at=%v", closed.Data.Status, closed.Data.ClosedAt)
	}

	status, archived := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+created.Data.ID+"/archive",
		token,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected archive status: %d error=%+v", status, archived.Error)
	}
	if archived.Data.Status != "archived" {
		t.Fatalf("expected archived vacancy, got %s", archived.Data.Status)
	}

	status, invalidPublish := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		token,
		map[string]any{
			"title": "Incomplete Vacancy",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected second create status: %d error=%+v", status, invalidPublish.Error)
	}

	status, publishFailure := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+invalidPublish.Data.ID+"/publish",
		token,
		nil,
	)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("expected publish validation failure, got %d error=%+v", status, publishFailure.Error)
	}

	status, firstSlug := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		token,
		map[string]any{
			"title": "Duplicate Title",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected duplicate create status: %d error=%+v", status, firstSlug.Error)
	}

	status, secondSlug := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		token,
		map[string]any{
			"title": "Duplicate Title",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected duplicate second create status: %d error=%+v", status, secondSlug.Error)
	}
	if firstSlug.Data.Slug == secondSlug.Data.Slug {
		t.Fatalf("expected unique slugs, got %s", firstSlug.Data.Slug)
	}
}

func TestVacancyOwnershipAndAccessControl(t *testing.T) {
	fixture := testutil.NewAppFixture(t)

	recruiterOne := testutil.RegisterRecruiter(t, fixture.App, "owner@example.com", "Password123!", "Owner Co")
	recruiterTwo := testutil.RegisterRecruiter(t, fixture.App, "other@example.com", "Password123!", "Other Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "candidate@example.com", "Password123!")

	status, created := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiterOne.Tokens.AccessToken,
		map[string]any{
			"title": "Private Vacancy",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected create status: %d error=%+v", status, created.Error)
	}

	status, guestResp := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/recruiter/vacancies",
		"",
		nil,
	)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected guest unauthorized, got %d error=%+v", status, guestResp.Error)
	}

	status, candidateResp := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/recruiter/vacancies",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected candidate forbidden, got %d error=%+v", status, candidateResp.Error)
	}

	status, forbiddenUpdate := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPatch,
		"/api/v1/vacancies/"+created.Data.ID,
		recruiterTwo.Tokens.AccessToken,
		map[string]any{
			"description": "Attempted takeover",
		},
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected recruiter ownership violation, got %d error=%+v", status, forbiddenUpdate.Error)
	}

	status, forbiddenGet := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/recruiter/vacancies/"+created.Data.ID,
		recruiterTwo.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected recruiter detail ownership violation, got %d error=%+v", status, forbiddenGet.Error)
	}
}

func TestPublicVacancyBrowsingFiltersSortingAndPagination(t *testing.T) {
	fixture := testutil.NewAppFixture(t)

	recruiter := testutil.RegisterRecruiter(t, fixture.App, "browse-owner@example.com", "Password123!", "Browse Co")
	secondRecruiter := testutil.RegisterRecruiter(t, fixture.App, "browse-owner-2@example.com", "Password123!", "Data Co")

	backend := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Backend Engineer",
		"description":     "Go services",
		"employment_type": "full_time",
		"workplace_type":  "hybrid",
		"seniority_level": "senior",
		"city":            "Kyiv",
		"country":         "Ukraine",
		"salary_min":      2500,
		"salary_max":      4000,
		"salary_currency": "USD",
		"requirements":    "5+ years of Go experience\nSystem design skills\nPostgreSQL knowledge",
	})
	frontend := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Frontend Engineer",
		"description":     "React frontend",
		"employment_type": "contract",
		"workplace_type":  "remote",
		"seniority_level": "mid",
		"salary_min":      1800,
		"salary_max":      2200,
		"salary_currency": "USD",
		"requirements":    "3+ years of React experience\nTypeScript proficiency\nStrong CSS skills",
	})
	data := createAndPublishVacancy(t, fixture, secondRecruiter.Tokens.AccessToken, map[string]any{
		"title":           "Data Analyst",
		"description":     "SQL reporting",
		"employment_type": "part_time",
		"workplace_type":  "on_site",
		"seniority_level": "junior",
		"city":            "Warsaw",
		"country":         "Poland",
		"salary_min":      1200,
		"salary_max":      1600,
		"salary_currency": "USD",
		"requirements":    "SQL proficiency\nData visualization skills\nExcel expertise",
	})

	status, draft := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiter.Tokens.AccessToken,
		map[string]any{
			"title": "Hidden Draft",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected draft create status: %d error=%+v", status, draft.Error)
	}

	status, publicList := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies",
		"",
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected public list status: %d error=%+v", status, publicList.Error)
	}
	if len(publicList.Data) != 3 {
		t.Fatalf("expected 3 published vacancies, got %d", len(publicList.Data))
	}

	status, hiddenDetail := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+draft.Data.ID,
		"",
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected hidden draft detail, got %d error=%+v", status, hiddenDetail.Error)
	}

	status, cityFilter := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?city=Kyiv",
		"",
		nil,
	)
	if status != http.StatusOK || len(cityFilter.Data) != 1 || cityFilter.Data[0].ID != backend.ID {
		t.Fatalf("unexpected city filter result: status=%d items=%d first=%+v", status, len(cityFilter.Data), firstVacancy(cityFilter.Data))
	}

	status, remoteFilter := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?workplace_type=remote",
		"",
		nil,
	)
	if status != http.StatusOK || len(remoteFilter.Data) != 1 || remoteFilter.Data[0].ID != frontend.ID {
		t.Fatalf("unexpected remote filter result: status=%d items=%d first=%+v", status, len(remoteFilter.Data), firstVacancy(remoteFilter.Data))
	}

	status, companyFilter := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?company_id="+data.Company.ID,
		"",
		nil,
	)
	if status != http.StatusOK || len(companyFilter.Data) != 1 || companyFilter.Data[0].ID != data.ID {
		t.Fatalf("unexpected company filter result: status=%d items=%d first=%+v", status, len(companyFilter.Data), firstVacancy(companyFilter.Data))
	}

	status, salarySort := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?sort=salary_desc",
		"",
		nil,
	)
	if status != http.StatusOK || len(salarySort.Data) < 1 || salarySort.Data[0].ID != backend.ID {
		t.Fatalf("unexpected salary sort result: status=%d first=%+v", status, firstVacancy(salarySort.Data))
	}

	status, relevanceSort := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?q=Backend&sort=relevance",
		"",
		nil,
	)
	if status != http.StatusOK || len(relevanceSort.Data) < 1 || relevanceSort.Data[0].ID != backend.ID {
		t.Fatalf("unexpected relevance sort result: status=%d first=%+v", status, firstVacancy(relevanceSort.Data))
	}

	status, paged := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?sort=salary_desc&limit=2&offset=0",
		"",
		nil,
	)
	if status != http.StatusOK || len(paged.Data) != 2 {
		t.Fatalf("unexpected first page result: status=%d items=%d", status, len(paged.Data))
	}

	meta := decodeMeta(t, paged.Meta)
	if meta.NextOffset == nil || *meta.NextOffset != 2 {
		t.Fatalf("expected next_offset=2, got %+v", meta)
	}

	status, secondPage := testutil.DoJSONRequest[testutil.Envelope[[]dto.VacancySummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies?sort=salary_desc&limit=2&offset=2",
		"",
		nil,
	)
	if status != http.StatusOK || len(secondPage.Data) != 1 {
		t.Fatalf("unexpected second page result: status=%d items=%d", status, len(secondPage.Data))
	}

	status, closeResp := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+frontend.ID+"/close",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected close for public visibility status: %d error=%+v", status, closeResp.Error)
	}

	status, closedDetail := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+frontend.ID,
		"",
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected closed vacancy hidden from public detail, got %d error=%+v", status, closedDetail.Error)
	}
}

func createAndPublishVacancy(t *testing.T, fixture *testutil.AppFixture, token string, payload map[string]any) dto.VacancyDetailResponse {
	t.Helper()

	status, created := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		token,
		payload,
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected create status: %d error=%+v", status, created.Error)
	}

	status, published := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+created.Data.ID+"/publish",
		token,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected publish status: %d error=%+v", status, published.Error)
	}

	return published.Data
}

func decodeMeta(t *testing.T, raw json.RawMessage) dto.ListMetaResponse {
	t.Helper()

	var meta dto.ListMetaResponse
	if len(raw) == 0 || string(raw) == "null" {
		return meta
	}

	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatalf("unmarshal meta: %v raw=%s", err, string(raw))
	}

	return meta
}

func firstVacancy(items []dto.VacancySummaryResponse) any {
	if len(items) == 0 {
		return nil
	}

	return items[0]
}
