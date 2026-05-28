package dto

import "time"

type NotificationsQuery struct {
	IsRead string `query:"is_read" validate:"omitempty,oneof=true false"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `query:"offset" validate:"omitempty,min=0"`
}

type NotificationResponse struct {
	ID        string         `json:"id"`
	UserID    string         `json:"user_id"`
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Payload   map[string]any `json:"payload"`
	IsRead    bool           `json:"is_read"`
	ReadAt    *time.Time     `json:"read_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type NotificationsMetaResponse struct {
	Limit       int  `json:"limit"`
	Offset      int  `json:"offset"`
	Returned    int  `json:"returned"`
	NextOffset  *int `json:"next_offset,omitempty"`
	UnreadCount int  `json:"unread_count"`
}
