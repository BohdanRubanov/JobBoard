package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"course_work/internal/testutil"
	"course_work/internal/transport/http/dto"
)

func TestSavedJobsFlow(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "saved-recruiter@example.com", "Password123!", "Saved Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "saved-candidate@example.com", "Password123!")
	otherCandidate := testutil.RegisterCandidate(t, fixture.App, "saved-other@example.com", "Password123!")

	published := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Saved Backend Role",
		"description":     "Saved role",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})

	status, saved := testutil.DoJSONRequest[testutil.Envelope[dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/saved-jobs",
		candidate.Tokens.AccessToken,
		map[string]any{"vacancy_id": published.ID},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected save status: %d error=%+v", status, saved.Error)
	}
	if saved.Data.VacancyID != published.ID || saved.Data.Vacancy.Title != published.Title {
		t.Fatalf("unexpected saved job payload: %+v", saved.Data)
	}

	status, duplicate := testutil.DoJSONRequest[testutil.Envelope[dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/saved-jobs",
		candidate.Tokens.AccessToken,
		map[string]any{"vacancy_id": published.ID},
	)
	if status != http.StatusConflict {
		t.Fatalf("expected duplicate save conflict, got %d error=%+v", status, duplicate.Error)
	}

	status, list := testutil.DoJSONRequest[testutil.Envelope[[]dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/saved-jobs",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(list.Data) != 1 || list.Data[0].VacancyID != published.ID {
		t.Fatalf("unexpected saved jobs list: status=%d len=%d", status, len(list.Data))
	}

	status, otherList := testutil.DoJSONRequest[testutil.Envelope[[]dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/saved-jobs",
		otherCandidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(otherList.Data) != 0 {
		t.Fatalf("expected other candidate empty list, got status=%d len=%d", status, len(otherList.Data))
	}

	status, otherUnsave := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodDelete,
		"/api/v1/saved-jobs/"+published.ID,
		otherCandidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected other candidate unsave not found, got %d error=%+v", status, otherUnsave.Error)
	}

	status, unsaved := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodDelete,
		"/api/v1/saved-jobs/"+published.ID,
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected unsave status: %d error=%+v", status, unsaved.Error)
	}
}

func TestSavedJobsUnavailableVacanciesAndAccessControl(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "saved-ac-recruiter@example.com", "Password123!", "Saved Access Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "saved-ac-candidate@example.com", "Password123!")

	status, draft := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiter.Tokens.AccessToken,
		map[string]any{"title": "Draft Saved Role"},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected draft create status: %d error=%+v", status, draft.Error)
	}

	closed := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Closed Saved Role",
		"description":     "Closed saved",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})
	status, _ = testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+closed.ID+"/close",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected close status: %d", status)
	}

	status, archived := testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies",
		recruiter.Tokens.AccessToken,
		map[string]any{"title": "Archived Saved Role"},
	)
	if status != http.StatusCreated {
		t.Fatalf("unexpected archived create status: %d error=%+v", status, archived.Error)
	}
	status, _ = testutil.DoJSONRequest[testutil.Envelope[dto.VacancyDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/vacancies/"+archived.Data.ID+"/archive",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected archive status: %d", status)
	}

	for _, vacancyID := range []string{draft.Data.ID, closed.ID, archived.Data.ID} {
		status, response := testutil.DoJSONRequest[testutil.Envelope[dto.SavedJobResponse]](
			t,
			fixture.App,
			http.MethodPost,
			"/api/v1/saved-jobs",
			candidate.Tokens.AccessToken,
			map[string]any{"vacancy_id": vacancyID},
		)
		if status != http.StatusNotFound {
			t.Fatalf("expected unavailable vacancy hidden, got %d for %s error=%+v", status, vacancyID, response.Error)
		}
	}

	status, guest := testutil.DoJSONRequest[testutil.Envelope[[]dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/saved-jobs",
		"",
		nil,
	)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected guest unauthorized, got %d error=%+v", status, guest.Error)
	}

	status, recruiterResp := testutil.DoJSONRequest[testutil.Envelope[[]dto.SavedJobResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/saved-jobs",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusForbidden {
		t.Fatalf("expected recruiter forbidden, got %d error=%+v", status, recruiterResp.Error)
	}
}

func TestNotificationsFlowAndOwnership(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "notify-recruiter@example.com", "Password123!", "Notify Co")
	otherRecruiter := testutil.RegisterRecruiter(t, fixture.App, "notify-other-recruiter@example.com", "Password123!", "Notify Other Co")
	candidate := testutil.RegisterCandidate(t, fixture.App, "notify-candidate@example.com", "Password123!")

	vacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Notification Role",
		"description":     "Notification flow",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})
	application := applyToVacancy(t, fixture, candidate.Tokens.AccessToken, vacancy.ID)

	status, recruiterNotifications := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(recruiterNotifications.Data) != 1 {
		t.Fatalf("unexpected recruiter notifications: status=%d len=%d error=%+v", status, len(recruiterNotifications.Data), recruiterNotifications.Error)
	}
	meta := decodeNotificationsMeta(t, recruiterNotifications.Meta)
	if meta.UnreadCount != 1 {
		t.Fatalf("expected unread_count=1, got %+v", meta)
	}
	if recruiterNotifications.Data[0].Type != "application_submitted" {
		t.Fatalf("expected application_submitted notification, got %s", recruiterNotifications.Data[0].Type)
	}

	status, readByOther := testutil.DoJSONRequest[testutil.Envelope[dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/notifications/"+recruiterNotifications.Data[0].ID+"/read",
		otherRecruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected other user mark read not found, got %d error=%+v", status, readByOther.Error)
	}

	status, read := testutil.DoJSONRequest[testutil.Envelope[dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/notifications/"+recruiterNotifications.Data[0].ID+"/read",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || !read.Data.IsRead || read.Data.ReadAt == nil {
		t.Fatalf("unexpected mark read result: status=%d data=%+v error=%+v", status, read.Data, read.Error)
	}

	status, readFilter := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications?is_read=true",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(readFilter.Data) != 1 {
		t.Fatalf("unexpected read filter: status=%d len=%d", status, len(readFilter.Data))
	}

	status, _ = changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, application.ID, "reviewing")
	if status != http.StatusOK {
		t.Fatalf("unexpected stage update status: %d", status)
	}
	status, _ = changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, application.ID, "interview")
	if status != http.StatusOK {
		t.Fatalf("unexpected second stage update status: %d", status)
	}

	status, candidateNotifications := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications?limit=1",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(candidateNotifications.Data) != 1 {
		t.Fatalf("unexpected candidate notifications page: status=%d len=%d", status, len(candidateNotifications.Data))
	}
	candidateMeta := decodeNotificationsMeta(t, candidateNotifications.Meta)
	if candidateMeta.UnreadCount != 2 || candidateMeta.NextOffset == nil || *candidateMeta.NextOffset != 1 {
		t.Fatalf("unexpected candidate notification meta: %+v", candidateMeta)
	}

	status, unreadFilter := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications?is_read=false",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(unreadFilter.Data) != 2 {
		t.Fatalf("unexpected unread filter: status=%d len=%d", status, len(unreadFilter.Data))
	}

	status, allRead := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/notifications/read-all",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected read-all status: %d error=%+v", status, allRead.Error)
	}

	status, afterReadAll := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications",
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || decodeNotificationsMeta(t, afterReadAll.Meta).UnreadCount != 0 {
		t.Fatalf("expected unread_count=0 after read all, got status=%d meta=%+v", status, decodeNotificationsMeta(t, afterReadAll.Meta))
	}

	status, deleteOther := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodDelete,
		"/api/v1/notifications/"+recruiterNotifications.Data[0].ID,
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusNotFound {
		t.Fatalf("expected delete other notification not found, got %d error=%+v", status, deleteOther.Error)
	}

	status, deleted := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodDelete,
		"/api/v1/notifications/"+candidateNotifications.Data[0].ID,
		candidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected delete status: %d error=%+v", status, deleted.Error)
	}
}

func TestApplicationNotificationsForRejectHireAndSecurityAlert(t *testing.T) {
	fixture := testutil.NewAppFixture(t)
	recruiter := testutil.RegisterRecruiter(t, fixture.App, "notify-actions-recruiter@example.com", "Password123!", "Notify Actions Co")
	rejectCandidate := testutil.RegisterCandidate(t, fixture.App, "notify-reject-candidate@example.com", "Password123!")
	hireCandidate := testutil.RegisterCandidate(t, fixture.App, "notify-hire-candidate@example.com", "Password123!")

	rejectVacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Reject Notification Role",
		"description":     "Reject notification",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})
	hireVacancy := createAndPublishVacancy(t, fixture, recruiter.Tokens.AccessToken, map[string]any{
		"title":           "Hire Notification Role",
		"description":     "Hire notification",
		"employment_type": "full_time",
		"workplace_type":  "remote",
	})

	rejectedApplication := applyToVacancy(t, fixture, rejectCandidate.Tokens.AccessToken, rejectVacancy.ID)
	status, rejectResponse := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+rejectedApplication.ID+"/reject",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected reject status: %d error=%+v", status, rejectResponse.Error)
	}

	status, rejectNotifications := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications",
		rejectCandidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || len(rejectNotifications.Data) != 1 || rejectNotifications.Data[0].Type != "application_rejected" {
		t.Fatalf("unexpected rejected notification: status=%d data=%+v error=%+v", status, rejectNotifications.Data, rejectNotifications.Error)
	}

	hiredApplication := applyToVacancy(t, fixture, hireCandidate.Tokens.AccessToken, hireVacancy.ID)
	status, _ = changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, hiredApplication.ID, "reviewing")
	if status != http.StatusOK {
		t.Fatalf("unexpected reviewing status: %d", status)
	}
	status, _ = changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, hiredApplication.ID, "interview")
	if status != http.StatusOK {
		t.Fatalf("unexpected interview status: %d", status)
	}
	status, _ = changeApplicationStage(t, fixture, recruiter.Tokens.AccessToken, hiredApplication.ID, "offer")
	if status != http.StatusOK {
		t.Fatalf("unexpected offer status: %d", status)
	}
	status, hireResponse := testutil.DoJSONRequest[testutil.Envelope[dto.ApplicationDetailResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/applications/"+hiredApplication.ID+"/hire",
		recruiter.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected hire status: %d error=%+v", status, hireResponse.Error)
	}

	status, hireNotifications := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications",
		hireCandidate.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected hire notifications status: %d error=%+v", status, hireNotifications.Error)
	}
	if !containsNotificationType(hireNotifications.Data, "application_hired") {
		t.Fatalf("expected application_hired notification, got %+v", hireNotifications.Data)
	}

	status, passwordChanged := testutil.DoJSONRequest[testutil.Envelope[dto.MessageResponse]](
		t,
		fixture.App,
		http.MethodPost,
		"/api/v1/security/change-password",
		hireCandidate.Tokens.AccessToken,
		map[string]any{
			"current_password": "Password123!",
			"new_password":     "Password456!",
		},
	)
	if status != http.StatusOK {
		t.Fatalf("unexpected password change status: %d error=%+v", status, passwordChanged.Error)
	}

	status, login := testutil.Login(t, fixture.App, "notify-hire-candidate@example.com", "Password456!")
	if status != http.StatusOK {
		t.Fatalf("unexpected login after password change: %d error=%+v", status, login.Error)
	}

	status, securityNotifications := testutil.DoJSONRequest[testutil.Envelope[[]dto.NotificationResponse]](
		t,
		fixture.App,
		http.MethodGet,
		"/api/v1/notifications",
		login.Data.Tokens.AccessToken,
		nil,
	)
	if status != http.StatusOK || !containsNotificationType(securityNotifications.Data, "security_alert") {
		t.Fatalf("expected security alert notification, status=%d data=%+v error=%+v", status, securityNotifications.Data, securityNotifications.Error)
	}
}

func decodeNotificationsMeta(t *testing.T, raw json.RawMessage) dto.NotificationsMetaResponse {
	t.Helper()

	var meta dto.NotificationsMetaResponse
	if len(raw) == 0 || string(raw) == "null" {
		return meta
	}

	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatalf("unmarshal notifications meta: %v raw=%s", err, string(raw))
	}

	return meta
}

func containsNotificationType(items []dto.NotificationResponse, notificationType string) bool {
	for _, item := range items {
		if item.Type == notificationType {
			return true
		}
	}
	return false
}
