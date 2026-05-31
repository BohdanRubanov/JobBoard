package notification

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type UseCase interface {
	List(ctx context.Context, userID uuid.UUID, input ListInput) (*ListResult, error)
	MarkRead(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) (*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) error
	Delete(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) error
	Create(ctx context.Context, input CreateInput) (*domain.Notification, error)
}

type Creator interface {
	Create(ctx context.Context, input CreateInput) (*domain.Notification, error)
}

type Service struct {
	notifications domain.NotificationRepository
	logger        *zap.Logger
}

type CreateInput struct {
	UserID  uuid.UUID
	Type    string
	Title   string
	Body    string
	Payload map[string]any
}

type ListInput struct {
	IsRead *bool
	Limit  int
	Offset int
}

type ListResult struct {
	Items       []domain.Notification
	UnreadCount int
	Limit       int
	Offset      int
	NextOffset  *int
}

func NewService(notifications domain.NotificationRepository, logger *zap.Logger) *Service {
	return &Service{
		notifications: notifications,
		logger:        logger,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.Notification, error) {
	if input.UserID == uuid.Nil {
		return nil, apperrors.Validation("некоректне сповіщення", map[string]string{
			"user_id": "ідентифікатор користувача є обов'язковим",
		})
	}

	notificationType := strings.TrimSpace(input.Type)
	title := strings.TrimSpace(input.Title)
	body := strings.TrimSpace(input.Body)
	if notificationType == "" || title == "" || body == "" {
		return nil, apperrors.Validation("некоректне сповіщення", map[string]string{
			"type":  "тип сповіщення є обов'язковим",
			"title": "назва є обов'язковою",
			"body":  "текст є обов'язковим",
		})
	}

	notification := &domain.Notification{
		UserID:  input.UserID,
		Type:    notificationType,
		Title:   title,
		Body:    body,
		Payload: input.Payload,
		IsRead:  false,
	}
	if notification.Payload == nil {
		notification.Payload = map[string]any{}
	}

	if err := s.notifications.Create(ctx, notification); err != nil {
		return nil, err
	}

	s.logger.Info("notification created",
		zap.String("user_id", input.UserID.String()),
		zap.String("notification_id", notification.ID.String()),
		zap.String("type", notification.Type),
	)

	return notification, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, input ListInput) (*ListResult, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	items, err := s.notifications.ListByUserID(ctx, domain.NotificationListParams{
		UserID: userID,
		IsRead: input.IsRead,
		Limit:  limit + 1,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	unreadCount, err := s.notifications.CountUnreadByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := &ListResult{
		Items:       items,
		UnreadCount: unreadCount,
		Limit:       limit,
		Offset:      offset,
	}
	if len(items) > limit {
		result.Items = items[:limit]
		next := offset + limit
		result.NextOffset = &next
	}

	return result, nil
}

func (s *Service) MarkRead(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) (*domain.Notification, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	if notificationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "notification id is required",
		})
	}

	notification, err := s.notifications.MarkRead(ctx, userID, notificationID, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	s.logger.Info("notification read",
		zap.String("user_id", userID.String()),
		zap.String("notification_id", notificationID.String()),
	)

	return notification, nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if err := s.notifications.MarkAllRead(ctx, userID, time.Now().UTC()); err != nil {
		return err
	}

	s.logger.Info("notifications read all", zap.String("user_id", userID.String()))
	return nil
}

func (s *Service) Delete(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}

	if notificationID == uuid.Nil {
		return apperrors.Validation("некоректний запит", map[string]string{
			"id": "notification id is required",
		})
	}

	if err := s.notifications.Delete(ctx, userID, notificationID); err != nil {
		return err
	}

	s.logger.Info("notification deleted",
		zap.String("user_id", userID.String()),
		zap.String("notification_id", notificationID.String()),
	)

	return nil
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}

	if limit > maxListLimit {
		return maxListLimit
	}

	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}

	return offset
}
