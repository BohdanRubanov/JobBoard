package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	FilePurposeResume      = "resume"
	FilePurposeAvatar      = "avatar"
	FilePurposeCompanyLogo = "company_logo"
)

type File struct {
	ID           uuid.UUID
	OwnerUserID  uuid.UUID
	OriginalName string
	StoredName   string
	StoragePath  string
	PublicURL    string
	MimeType     string
	SizeBytes    int64
	Purpose      string
	CreatedAt    time.Time
}

type FileRepository interface {
	Create(ctx context.Context, file *File) error
	GetByID(ctx context.Context, fileID uuid.UUID) (*File, error)
	IsUsedByCompanyApplication(ctx context.Context, fileID uuid.UUID, companyID uuid.UUID) (bool, error)
}
