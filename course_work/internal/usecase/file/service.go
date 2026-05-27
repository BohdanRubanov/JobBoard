package file

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

const (
	maxResumeSizeBytes = 5 << 20
	maxAvatarSizeBytes = 2 << 20
)

type UseCase interface {
	UploadResume(ctx context.Context, actorUserID uuid.UUID, actorRole string, header *multipart.FileHeader) (*domain.File, error)
	UploadAvatar(ctx context.Context, actorUserID uuid.UUID, header *multipart.FileHeader) (*domain.File, error)
	DeleteAvatar(ctx context.Context, actorUserID uuid.UUID) error
	GetDownload(ctx context.Context, actorUserID uuid.UUID, actorRole string, fileID uuid.UUID) (*domain.File, error)
}

type Service struct {
	files             domain.FileRepository
	users             domain.UserRepository
	candidateProfiles domain.CandidateProfileRepository
	recruiterProfiles domain.RecruiterProfileRepository
	storageDir        string
	logger            *zap.Logger
}

func NewService(files domain.FileRepository, users domain.UserRepository, candidateProfiles domain.CandidateProfileRepository, recruiterProfiles domain.RecruiterProfileRepository, storageDir string, logger *zap.Logger) *Service {
	return &Service{
		files:             files,
		users:             users,
		candidateProfiles: candidateProfiles,
		recruiterProfiles: recruiterProfiles,
		storageDir:        storageDir,
		logger:            logger,
	}
}

func (s *Service) UploadResume(ctx context.Context, actorUserID uuid.UUID, actorRole string, header *multipart.FileHeader) (*domain.File, error) {
	if actorUserID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	if actorRole != domain.UserRoleCandidate {
		return nil, apperrors.Forbidden("потрібен доступ кандидата")
	}
	if header == nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "файл резюме є обов'язковим"})
	}
	if header.Size <= 0 || header.Size > maxResumeSizeBytes {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "резюме має бути не більше 5МБ"})
	}

	originalName := strings.TrimSpace(header.Filename)
	ext := strings.ToLower(filepath.Ext(originalName))
	if !isAllowedResumeExtension(ext) {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "резюме має бути у форматі PDF, DOCX або TXT"})
	}

	src, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded resume: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxResumeSizeBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read uploaded resume: %w", err)
	}
	if int64(len(data)) > maxResumeSizeBytes {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "резюме має бути не більше 5МБ"})
	}

	mimeType := normalizeMimeType(header.Header.Get("Content-Type"))
	detectedType := normalizeMimeType(http.DetectContentType(data))
	if !isAllowedResumeMime(ext, mimeType) && !isAllowedResumeMime(ext, detectedType) {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "тип MIME резюме не дозволений"})
	}
	if !isAllowedResumeMime(ext, mimeType) {
		mimeType = detectedType
	}

	fileID := uuid.New()
	storedName := fileID.String() + ext
	relativePath := filepath.Join("resumes", actorUserID.String(), storedName)
	absolutePath := filepath.Join(s.storageDir, relativePath)
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o750); err != nil {
		return nil, fmt.Errorf("create resume storage directory: %w", err)
	}
	if err := os.WriteFile(absolutePath, data, 0o640); err != nil {
		return nil, fmt.Errorf("store uploaded resume: %w", err)
	}

	record := &domain.File{
		ID:           fileID,
		OwnerUserID:  actorUserID,
		OriginalName: originalName,
		StoredName:   storedName,
		StoragePath:  absolutePath,
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
		Purpose:      domain.FilePurposeResume,
	}
	if err := s.files.Create(ctx, record); err != nil {
		return nil, err
	}
	if err := s.candidateProfiles.SetResumeFileID(ctx, actorUserID, record.ID); err != nil {
		return nil, err
	}

	s.logger.Info("resume uploaded", zap.String("user_id", actorUserID.String()), zap.String("file_id", record.ID.String()))
	return record, nil
}

func (s *Service) UploadAvatar(ctx context.Context, actorUserID uuid.UUID, header *multipart.FileHeader) (*domain.File, error) {
	if actorUserID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	if header == nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "зображення аватара є обов'язковим"})
	}
	if header.Size <= 0 || header.Size > maxAvatarSizeBytes {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "зображення аватара має бути не більше 2МБ"})
	}

	originalName := strings.TrimSpace(header.Filename)
	ext := strings.ToLower(filepath.Ext(originalName))
	if !isAllowedAvatarExtension(ext) {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "аватар має бути JPG, PNG або WebP"})
	}

	src, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded avatar: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxAvatarSizeBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read uploaded avatar: %w", err)
	}
	if int64(len(data)) > maxAvatarSizeBytes {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "зображення аватара має бути не більше 2МБ"})
	}

	mimeType := normalizeMimeType(header.Header.Get("Content-Type"))
	detectedType := normalizeMimeType(http.DetectContentType(data))
	if !isAllowedAvatarMime(ext, mimeType) && !isAllowedAvatarMime(ext, detectedType) {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"file": "тип MIME аватара не дозволений"})
	}
	if !isAllowedAvatarMime(ext, mimeType) {
		mimeType = detectedType
	}

	fileID := uuid.New()
	storedName := fileID.String() + ext
	relativePath := filepath.Join("avatars", actorUserID.String(), storedName)
	absolutePath := filepath.Join(s.storageDir, relativePath)
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o750); err != nil {
		return nil, fmt.Errorf("create avatar storage directory: %w", err)
	}
	if err := os.WriteFile(absolutePath, data, 0o640); err != nil {
		return nil, fmt.Errorf("store uploaded avatar: %w", err)
	}

	record := &domain.File{
		ID:           fileID,
		OwnerUserID:  actorUserID,
		OriginalName: originalName,
		StoredName:   storedName,
		StoragePath:  absolutePath,
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
		Purpose:      domain.FilePurposeAvatar,
	}
	if err := s.files.Create(ctx, record); err != nil {
		return nil, err
	}
	if err := s.users.SetAvatar(ctx, actorUserID, &record.ID, ""); err != nil {
		return nil, err
	}

	s.logger.Info("avatar uploaded", zap.String("user_id", actorUserID.String()), zap.String("file_id", record.ID.String()))
	return record, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, actorUserID uuid.UUID) error {
	if actorUserID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}
	if err := s.users.SetAvatar(ctx, actorUserID, nil, ""); err != nil {
		return err
	}
	s.logger.Info("avatar removed", zap.String("user_id", actorUserID.String()))
	return nil
}

func (s *Service) GetDownload(ctx context.Context, actorUserID uuid.UUID, actorRole string, fileID uuid.UUID) (*domain.File, error) {
	if actorUserID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}
	if fileID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор файлу є обов'язковим"})
	}

	file, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if file.OwnerUserID == actorUserID {
		return file, nil
	}
	if actorRole != domain.UserRoleRecruiter {
		return nil, apperrors.Forbidden("не можна завантажити цей файл")
	}

	profile, err := s.recruiterProfiles.GetByUserID(ctx, actorUserID)
	if err != nil {
		return nil, err
	}
	allowed, err := s.files.IsUsedByCompanyApplication(ctx, fileID, profile.CompanyID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, apperrors.Forbidden("не можна завантажити цей файл")
	}

	return file, nil
}

func normalizeMimeType(value string) string {
	return strings.ToLower(strings.TrimSpace(strings.Split(value, ";")[0]))
}

func isAllowedResumeExtension(ext string) bool {
	switch ext {
	case ".pdf", ".docx", ".txt":
		return true
	default:
		return false
	}
}

func isAllowedResumeMime(ext string, mimeType string) bool {
	if mimeType == "" {
		return false
	}

	switch ext {
	case ".pdf":
		return mimeType == "application/pdf"
	case ".docx":
		return mimeType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" || mimeType == "application/zip"
	case ".txt":
		return strings.HasPrefix(mimeType, "text/plain") || strings.HasPrefix(mimeType, "text/")
	default:
		return false
	}
}

func isAllowedAvatarExtension(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

func isAllowedAvatarMime(ext string, mimeType string) bool {
	if mimeType == "" {
		return false
	}

	switch ext {
	case ".jpg", ".jpeg":
		return mimeType == "image/jpeg"
	case ".png":
		return mimeType == "image/png"
	case ".webp":
		return mimeType == "image/webp"
	default:
		return false
	}
}
