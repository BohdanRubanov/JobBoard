package http_test

import (
	"net/http"
	"testing"

	"course_work/internal/testutil"
	"course_work/internal/transport/http/dto"
)

func TestCandidateApplicationFlow(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "apps-recruiter@example.com", "Password123!", "Apps Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "apps-candidate@example.com", "Password123!")
	otherCandidate := testutil.RegisterCandidate(t, fixture.App, "apps-other-candidate@example.com", "Password123!")

	published := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Platform Engineer",
		"description":     "Build backend services",
		"employment_type": "full_time",
		"workplace_type":  "remote",
		"seniority_level": "senior",
		"salary_min":      3000,
		"salary_max":      5000,
		"salary_currency": "USD",
	})

	status, applied := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+published.ID+"/applications",
		candidate.Tokens.AccessToken,
		map[string]any{
			"cover_letter": "I have production Go experience.",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected apply status: %d error=%+v", status, applied.Error)
	}
	if applied.Data.Stage != "submitted" || applied.Data.Status != "active" {
		t.Fatalf("expected submitted active application, got stage=%s status=%s", applied.Data.Stage, applied.Data.Status)
	}
	if applied.Data.Vacancy.ID != published.ID {
		t.Fatalf("expected vacancy id %s, got %s", published.ID, applied.Data.Vacancy.ID)
	}

	status, duplicate := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+published.ID+"/applications",
		candidate.Tokens.AccessToken,
		map[string]any{},
	)
	if status != http.StatusConflict {
		t.Fatalf("expected duplicate apply conflict, got %d error=%+v", status, duplicate.Error)
	}

	status, myApps := testutil.DoJSONRequest[testutil.Envelope[[]dto.ApplicationSummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/applications/me",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(myApps.Data) != 1 || myApps.Data[0].ID != applied.Data.ID {
		t.Fatalf("unexpected my applications result: status=%d len=%d", status, len(myApps.Data))
	}

	status, detail := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/applications/"+applied.Data.ID,
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || detail.Data.ID != applied.Data.ID {
		t.Fatalf("unexpected candidate detail result: status=%d error=%+v", status, detail.Error)
	}

	status, otherAccess := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/applications/"+applied.Data.ID,
		otherCandidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected other candidate application access hidden, got %d error=%+v", status, otherAccess.Error)
	}

	status, withdrawn := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+applied.Data.ID+"/withdraw",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected withdraw status: %d error=%+v", status, withdrawn.Error)
	}
	if withdrawn.Data.Status != "withdrawn" {
		t.Fatalf("expected withdrawn status, got %s", withdrawn.Data.Status)
	}
}

func TestCandidateCannotApplyToUnavailableVacancies(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "unavailable-recruiter@example.com", "Password123!", "Unavailable Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "unavailable-candidate@example.com", "Password123!")

	status, draft := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiter.Tokens.AccessToken,
		map[string]any{
			"title": "Draft Role",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected draft create status: %d error=%+v", status, draft.Error)
	}

	closed := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Closed Role",
		"description":     "Closed",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})
	status, closeResp := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+closed.ID+"/close",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected close status: %d error=%+v", status, closeResp.Error)
	}

	status, archived := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiter.Tokens.AccessToken,
		map[string]any{
			"title": "Archived Role",
		},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected archived create status: %d error=%+v", status, archived.Error)
	}
	status, archiveResp := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+archived.Data.ID+"/archive",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected archive status: %d error=%+v", status, archiveResp.Error)
	}

	for _, vacancyID := range []string{draft.Data.ID, closed.ID, archived.Data.ID} {
		status, response := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
			t,
			fixture.App,
			http.MethodPost,
			"/api/v1/vacancies/"+vacancyID+"/applications",
			candidate.Tokens.AccessToken,
			map[string]any{},
		)
		if status != http.StatusNotFound {
			t.Fatalf("expected unavailable vacancy hidden, got %d for vacancy %s error=%+v", status, vacancyID, response.Error)
		}
	}
}

func TestApplicationRoleAccessControl(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "roles-recruiter@example.com", "Password123!", "Roles Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "roles-candidate@example.com", "Password123!")

	vacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Access Control Role",
		"description":     "Access control",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})

	status, guestApply := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+vacancy.ID+"/applications",
		"",
		map[string]any{},
	)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected guest apply unauthorized, got %d error=%+v", status, guestApply.Error)
	}

	status, recruiterApply := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+vacancy.ID+"/applications",
		recruiter.Tokens.AccessToken,
		map[string]any{},
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected recruiter apply forbidden, got %d error=%+v", status, recruiterApply.Error)
	}

	status, candidateApplicants := testutil.DoJSONRequest[testutil.Envelope[[]dto.ApplicantSummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+vacancy.ID+"/applicants",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected candidate applicant list forbidden, got %d error=%+v", status, candidateApplicants.Error)
	}

	status, candidateStage := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPatch,
		"/api/v1/applications/00000000-0000-0000-0000-000000000001/stage",
		candidate.Tokens.AccessToken,
		map[string]any{
			"stage": "reviewing",
		},
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected candidate stage update forbidden, got %d error=%+v", status, candidateStage.Error)
	}
}

func TestRecruiterApplicantFlowAndTransitions(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "pipeline-recruiter@example.com", "Password123!", "Pipeline Co")
	otherRecruiter := testutil.RegisterRecruiter(t, fixture.App, "pipeline-other-recruiter@example.com", "Password123!", "Other Pipeline Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "pipeline-candidate@example.com", "Password123!")
	otherCandidate := testutil.RegisterCandidate(t, fixture.App, "pipeline-other-candidate@example.com", "Password123!")

	vacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Pipeline Engineer",
		"description":     "Own application workflows",
		"employment_type": "full_time",
		"workplace_type":  "hybrid",
		"city":            "Kyiv",
		"country":         "Ukraine",
	})
	otherVacancy := createAndPublishVacancy(t, fixture, otherRecruiter.Tokens.AccessToken, map[string]any{
		"title":           "Other Company Role",
		"description":     "Other",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})

	application := applyToVacancy(t, fixture, candidate.Tokens.AccessToken, vacancy.ID)
	otherApplication := applyToVacancy(t, fixture, otherCandidate.Tokens.AccessToken, otherVacancy.ID)

	status, applicants := testutil.DoJSONRequest[testutil.Envelope[[]dto.ApplicantSummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+vacancy.ID+"/applicants",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(applicants.Data) != 1 || applicants.Data[0].ID != application.ID {
		t.Fatalf("unexpected applicants result: status=%d len=%d", status, len(applicants.Data))
	}

	status, filtered := testutil.DoJSONRequest[testutil.Envelope[[]dto.ApplicantSummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+vacancy.ID+"/applicants?q=Cand&stage=submitted&status=active&sort=oldest",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(filtered.Data) != 1 {
		t.Fatalf("unexpected filtered applicants result: status=%d len=%d", status, len(filtered.Data))
	}

	status, forbiddenApplicants := testutil.DoJSONRequest[testutil.Envelope[[]dto.ApplicantSummaryResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/vacancies/"+vacancy.ID+"/applicants",
		otherRecruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected other recruiter applicant list forbidden, got %d error=%+v", status, forbiddenApplicants.Error)
	}

	status, recruiterDetail := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/recruiter/applications/"+application.ID,
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || recruiterDetail.Data.ID != application.ID {
		t.Fatalf("unexpected recruiter detail: status=%d error=%+v", status, recruiterDetail.Error)
	}

	status, forbiddenDetail := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/recruiter/applications/"+otherApplication.ID,
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected other company application forbidden, got %d error=%+v", status, forbiddenDetail.Error)
	}

	status, reviewing := changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, application.ID, "reviewing")
	if status != http.StatusOK || reviewing.Stage != "reviewing" {
		t.Fatalf("expected reviewing stage, got status=%d app=%+v", status, reviewing)
	}

	status, invalid := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPatch,
		"/api/v1/applications/"+application.ID+"/stage",
		recruiter.Tokens.AccessToken,
		map[string]any{
			"stage": "offer",
		},
	)
	if status != http.StatusConflict {
		t.Fatalf("expected invalid transition conflict, got %d error=%+v", status, invalid.Error)
	}

	status, interview := changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, application.ID, "interview")
	if status != http.StatusOK || interview.Stage != "interview" {
		t.Fatalf("expected interview stage, got status=%d app=%+v", status, interview)
	}

	status, offer := changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, application.ID, "offer")
	if status != http.StatusOK || offer.Stage != "offer" {
		t.Fatalf("expected offer stage, got status=%d app=%+v", status, offer)
	}

	status, hired := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+application.ID+"/hire",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || hired.Data.Stage != "hired" || hired.Data.Status != "hired" {
		t.Fatalf("unexpected hire result: status=%d app=%+v error=%+v", status, hired.Data, hired.Error)
	}

	status, withdrawHired := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+application.ID+"/withdraw",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusConflict {
		t.Fatalf("expected hired withdraw conflict, got %d error=%+v", status, withdrawHired.Error)
	}
}

func TestRejectApplicationAndWithdrawRules(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "reject-recruiter@example.com", "Password123!", "Reject Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "reject-candidate@example.com", "Password123!")

	vacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Rejectable Role",
		"description":     "Reject flow",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})
	application := applyToVacancy(t, fixture, candidate.Tokens.AccessToken, vacancy.ID)

	status, rejected := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+application.ID+"/reject",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || rejected.Data.Stage != "rejected" || rejected.Data.Status != "rejected" {
		t.Fatalf("unexpected reject result: status=%d app=%+v error=%+v", status, rejected.Data, rejected.Error)
	}

	status, withdrawRejected := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+application.ID+"/withdraw",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusConflict {
		t.Fatalf("expected rejected withdraw conflict, got %d error=%+v", status, withdrawRejected.Error)
	}
}

func applyToVacancy(t *testing.T, fixture *testutil.AppFixture, candidateToken string, vacancyID string) dto.ApplicationDetailResponse {
	t.Helper()

	status, response := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+vacancyID+"/applications",
		candidateToken,
		map[string]any{},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected apply status: %d error=%+v", status, response.Error)
	}

	return response.Data
}

func changeApplicationStage(t *testing.T, fixture *testutil.AppFixture, recruiterToken string, applicationID string, stage string) (int, dto.ApplicationDetailResponse) {
	t.Helper()

	status, response := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPatch,
		"/api/v1/applications/"+applicationID+"/stage",
		recruiterToken,
		map[string]any{
			"stage": stage,
		},
	)

	return status, response.Data
}
