package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/platform/db"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

func (r *NotificationRepository) Create(ctx context.Context, notification *domain.Notification) error {
	const query = `
INSERT INTO notifications (
	user_id,
	type,
	title,
	body,
	payload,
	is_read,
	read_at
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, created_at;
`

	payload, err := json.Marshal(notification.Payload)
	if err != nil {
		return fmt.Errorf("marshal notification payload: %w", err)
	}

	err = db.QuerierFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		notification.UserID,
		notification.Type,
		notification.Title,
		notification.Body,
		payload,
		notification.IsRead,
		notification.ReadAt,
	).Scan(&notification.ID, &notification.CreatedAt)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}

	return nil
}

func (r *NotificationRepository) ListByUserID(ctx context.Context, params domain.NotificationListParams) ([]domain.Notification, error) {
	query := `
SELECT
	id,
	user_id,
	type,
	title,
	body,
	payload,
	is_read,
	read_at,
	created_at
FROM notifications
WHERE user_id = $1
`

	args := []any{params.UserID}
	if params.IsRead != nil {
		args = append(args, *params.IsRead)
		query += fmt.Sprintf("  AND is_read = $%d\n", len(args))
	}

	args = append(args, params.Limit, params.Offset)
	query += fmt.Sprintf("ORDER BY created_at DESC, id DESC\nLIMIT $%d OFFSET $%d;", len(args)-1, len(args))

	rows, err := db.QuerierFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Notification, 0)
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notifications: %w", err)
	}

	return items, nil
}

func (r *NotificationRepository) CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	const query = `
SELECT COUNT(*)
FROM notifications
WHERE user_id = $1
  AND is_read = FALSE;
`

	var count int
	if err := db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}

	return count, nil
}

func (r *NotificationRepository) MarkRead(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID, readAt time.Time) (*domain.Notification, error) {
	const query = `
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, $3)
WHERE id = $1
  AND user_id = $2
RETURNING
	id,
	user_id,
	type,
	title,
	body,
	payload,
	is_read,
	read_at,
	created_at;
`

	return scanNotification(db.QuerierFromContext(ctx, r.pool).QueryRow(ctx, query, notificationID, userID, readAt))
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID, readAt time.Time) error {
	const query = `
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, $2)
WHERE user_id = $1
  AND is_read = FALSE;
`

	if _, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, userID, readAt); err != nil {
		return fmt.Errorf("mark all notifications read: %w", err)
	}

	return nil
}

func (r *NotificationRepository) Delete(ctx context.Context, userID uuid.UUID, notificationID uuid.UUID) error {
	const query = `
DELETE FROM notifications
WHERE id = $1
  AND user_id = $2;
`

	tag, err := db.QuerierFromContext(ctx, r.pool).Exec(ctx, query, notificationID, userID)
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("notification not found")
	}

	return nil
}

func scanNotification(scanner rowScanner) (*domain.Notification, error) {
	var (
		notification domain.Notification
		payload      []byte
		readAt       pgtype.Timestamptz
	)

	err := scanner.Scan(
		&notification.ID,
		&notification.UserID,
		&notification.Type,
		&notification.Title,
		&notification.Body,
		&payload,
		&notification.IsRead,
		&readAt,
		&notification.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("notification not found")
		}
		return nil, fmt.Errorf("scan notification: %w", err)
	}

	notification.ReadAt = timePtrFromTimestamptz(readAt)
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &notification.Payload); err != nil {
			return nil, fmt.Errorf("unmarshal notification payload: %w", err)
		}
	}
	if notification.Payload == nil {
		notification.Payload = map[string]any{}
	}

	return &notification, nil
}
