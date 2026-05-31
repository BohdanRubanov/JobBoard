package email

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"course_work/internal/config"
	"course_work/internal/domain"
)

func TestBuildFrontendLinkEscapesVerificationToken(t *testing.T) {
	link := buildFrontendLink("http://localhost:3000/", "/auth/verify-email", "token+/=")

	if link != "http://localhost:3000/auth/verify-email?token=token%2B%2F%3D" {
		t.Fatalf("unexpected verification link: %s", link)
	}
}

func TestSenderLogsEmailVerificationWithoutRawTokenSubject(t *testing.T) {
	core, observed := observer.New(zap.InfoLevel)
	sender := NewSender(zap.New(core), config.EmailConfig{
		Adapter:     "log",
		From:        "noreply@example.local",
		FrontendURL: "http://localhost:3000",
	})

	err := sender.SendEmailVerification(context.Background(), domain.User{
		ID:    uuid.New(),
		Email: "candidate@example.com",
	}, "verify-token")
	if err != nil {
		t.Fatalf("send email verification: %v", err)
	}

	if observed.Len() != 1 {
		t.Fatalf("expected one email log, got %d", observed.Len())
	}

	entry := observed.All()[0]
	if subject := entry.ContextMap()["subject"]; subject != "Підтвердіть вашу електронну адресу" {
		t.Fatalf("unexpected subject: %v", subject)
	}
	if strings.Contains(entry.Message, "verify-token") {
		t.Fatalf("log message should not contain raw token")
	}
}
