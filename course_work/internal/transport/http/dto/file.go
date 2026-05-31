package dto

import "time"

type FileResponse struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	URL          string    `json:"url,omitempty"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Purpose      string    `json:"purpose"`
	CreatedAt    time.Time `json:"created_at"`
}
