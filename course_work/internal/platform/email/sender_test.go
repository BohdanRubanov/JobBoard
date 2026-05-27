package email

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"course_work/internal/domain"
)

func TestSenderLogsAuthAndApplicationEmailHooks(t *testing.T) {
	core, observed := observer.New(zap.InfoLevel)
	sender := NewSender(zap.New(core))

	user := domain.User{
		ID:    uuid.New(),
		Email: "candidate@example.com",
	}
	application := domain.ApplicationDetail{
		Application: domain.Application{
			ID:        uuid.New(),
			VacancyID: uuid.New(),
			Stage:     domain.ApplicationStageReviewing,
			Status:    domain.ApplicationStatusActive,
			AppliedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		},
	}

	ctx := context.Background()
	if err := sender.SendPasswordReset(ctx, user, "reset-token"); err != nil {
		t.Fatalf("send password reset: %v", err)
	}
	if err := sender.SendEmailVerification(ctx, user, "verify-token"); err != nil {
		t.Fatalf("send email verification: %v", err)
	}
	if err := sender.SendApplicationSubmitted(ctx, user, application); err != nil {
		t.Fatalf("send application submitted: %v", err)
	}
	if err := sender.SendApplicationStageChanged(ctx, user, application); err != nil {
		t.Fatalf("send application stage changed: %v", err)
	}
	if err := sender.SendApplicationRejected(ctx, user, application); err != nil {
		t.Fatalf("send application rejected: %v", err)
	}
	if err := sender.SendApplicationHired(ctx, user, application); err != nil {
		t.Fatalf("send application hired: %v", err)
	}

	if observed.Len() != 6 {
		t.Fatalf("expected 6 email hook logs, got %d", observed.Len())
	}
}
