package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	NotificationTypeApplicationSubmitted    = "application_submitted"
	NotificationTypeApplicationStageChanged = "application_stage_changed"
	NotificationTypeApplicationRejected     = "application_rejected"
	NotificationTypeApplicationHired        = "application_hired"
	NotificationTypeVacancySaved            = "vacancy_saved"
	NotificationTypeSecurityAlert           = "security_alert"
	NotificationTypeSystem                  = "system"
	NotificationTypeInterviewScheduled      = "interview_scheduled"
	NotificationTypeInterviewRescheduled    = "interview_rescheduled"
	NotificationTypeInterviewCancelled      = "interview_cancelled"
)

type Notification struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Type      string
	Title     string
	Body      string
	Payload   map[string]any
	IsRead    bool
	ReadAt    *time.Time
	CreatedAt time.Time
}

type NotificationListParams struct {
	UserID uuid.UUID
	IsRead *bool
	Limit  int
	Offset int
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *Notification) error
	ListByUserID(ctx context.Context, params NotificationListParams) ([]Notification, error)
	CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int, error)
	MarkRead(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID, readAt time.Time) (*Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID, readAt time.Time) error
	Delete(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) error
}
