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
	maxResumeSizeBytes      = 5 << 20
	maxAvatarSizeBytes      = 2 << 20
	maxCompanyLogoSizeBytes = 2 << 20
)

type UseCase interface {
	UploadResume(ctx context.Context, actorUserID uuid.UUID, actorRole string, header *multipart.FileHeader) (*domain.File, error)
	UploadAvatar(ctx context.Context, actorUserID uuid.UUID, header *multipart.FileHeader) (*domain.File, error)
	DeleteAvatar(ctx context.Context, actorUserID uuid.UUID) error
	GetDownload(ctx context.Context, actorUserID uuid.UUID, actorRole string, fileID uuid.UUID) (*domain.File, error)
	UploadCompanyLogoFile(ctx context.Context, ownerUserID uuid.UUID, companyID uuid.UUID, header *multipart.FileHeader) (string, error)
	GetAvatarPath(filename string) (string, error)
	GetCompanyLogoPath(filename string) (string, error)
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
	s := &Service{
		files:             files,
		users:             users,
		candidateProfiles: candidateProfiles,
		recruiterProfiles: recruiterProfiles,
		storageDir:        normalizeStorageDir(storageDir),
		logger:            logger,
	}
	s.ensureStorageRoots()
	return s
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
	absolutePath := filepath.Join(s.storageDir, "resumes", storedName)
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
		return nil, avatarBadRequest("зображення аватара є обов'язковим")
	}
	if header.Size <= 0 || header.Size > maxAvatarSizeBytes {
		return nil, avatarBadRequest("зображення аватара має бути не більше 2МБ")
	}

	originalName := strings.TrimSpace(header.Filename)
	ext := strings.ToLower(filepath.Ext(originalName))
	if !isAllowedAvatarExtension(ext) {
		return nil, avatarBadRequest("аватар має бути JPG, PNG або WebP")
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
		return nil, avatarBadRequest("зображення аватара має бути не більше 2МБ")
	}

	mimeType := normalizeMimeType(header.Header.Get("Content-Type"))
	detectedType := normalizeMimeType(http.DetectContentType(data))
	if !isAllowedAvatarMime(ext, mimeType) && !isAllowedAvatarMime(ext, detectedType) {
		return nil, avatarBadRequest("тип MIME аватара не дозволений")
	}
	if !isAllowedAvatarMime(ext, mimeType) {
		mimeType = detectedType
	}

	storedName := actorUserID.String() + ext
	absolutePath := filepath.Join(s.storageDir, "avatars", storedName)
	if err := os.WriteFile(absolutePath, data, 0o640); err != nil {
		return nil, fmt.Errorf("store uploaded avatar: %w", err)
	}

	fileID := uuid.New()
	record := &domain.File{
		ID:           fileID,
		OwnerUserID:  actorUserID,
		OriginalName: originalName,
		StoredName:   storedName,
		StoragePath:  absolutePath,
		PublicURL:    avatarPublicURL(storedName),
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
		Purpose:      domain.FilePurposeAvatar,
	}
	if err := s.files.Create(ctx, record); err != nil {
		return nil, err
	}
	if err := s.users.SetAvatar(ctx, actorUserID, &record.ID, record.PublicURL); err != nil {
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

func (s *Service) UploadCompanyLogoFile(ctx context.Context, ownerUserID uuid.UUID, companyID uuid.UUID, header *multipart.FileHeader) (string, error) {
	if ownerUserID == uuid.Nil || companyID == uuid.Nil {
		return "", apperrors.Unauthorized("потрібна автентифікація")
	}
	if header == nil {
		return "", companyLogoBadRequest("файл логотипу є обов'язковим")
	}
	if header.Size <= 0 || header.Size > maxCompanyLogoSizeBytes {
		return "", companyLogoBadRequest("Максимальний розмір файлу — 2 МБ")
	}

	originalName := strings.TrimSpace(header.Filename)
	ext := strings.ToLower(filepath.Ext(originalName))
	if !isAllowedAvatarExtension(ext) {
		return "", companyLogoBadRequest("Файл має бути у форматі JPG, PNG або WebP")
	}

	src, err := header.Open()
	if err != nil {
		return "", fmt.Errorf("open uploaded logo: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxCompanyLogoSizeBytes+1))
	if err != nil {
		return "", fmt.Errorf("read uploaded logo: %w", err)
	}
	if int64(len(data)) > maxCompanyLogoSizeBytes {
		return "", companyLogoBadRequest("Максимальний розмір файлу — 2 МБ")
	}

	mimeType := normalizeMimeType(header.Header.Get("Content-Type"))
	detectedType := normalizeMimeType(http.DetectContentType(data))
	if !isAllowedAvatarMime(ext, mimeType) && !isAllowedAvatarMime(ext, detectedType) {
		return "", companyLogoBadRequest("Файл має бути у форматі JPG, PNG або WebP")
	}
	if !isAllowedAvatarMime(ext, mimeType) {
		mimeType = detectedType
	}

	storedName := companyID.String() + ext
	absolutePath := filepath.Join(s.storageDir, "logos", storedName)
	if err := os.WriteFile(absolutePath, data, 0o640); err != nil {
		return "", fmt.Errorf("store uploaded logo: %w", err)
	}

	fileID := uuid.New()
	record := &domain.File{
		ID:           fileID,
		OwnerUserID:  ownerUserID,
		OriginalName: originalName,
		StoredName:   storedName,
		StoragePath:  absolutePath,
		PublicURL:    companyLogoPublicURL(storedName),
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
		Purpose:      domain.FilePurposeCompanyLogo,
	}
	if err := s.files.Create(ctx, record); err != nil {
		return "", err
	}

	s.logger.Info(
		"company logo uploaded",
		zap.String("owner_user_id", ownerUserID.String()),
		zap.String("company_id", companyID.String()),
		zap.String("file_id", record.ID.String()),
		zap.String("storage_path", record.StoragePath),
		zap.String("public_url", record.PublicURL),
	)
	return record.PublicURL, nil
}

func normalizeStorageDir(storageDir string) string {
	storageDir = strings.TrimSpace(storageDir)
	if storageDir == "" {
		storageDir = filepath.Join("storage", "uploads")
	}
	if abs, err := filepath.Abs(storageDir); err == nil {
		return abs
	}
	return filepath.Clean(storageDir)
}

func (s *Service) ensureStorageRoots() {
	for _, dir := range []string{
		s.storageDir,
		filepath.Join(s.storageDir, "resumes"),
		filepath.Join(s.storageDir, "avatars"),
		filepath.Join(s.storageDir, "logos"),
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil && s.logger != nil {
			s.logger.Warn("create upload storage directory failed", zap.String("dir", dir), zap.Error(err))
		}
	}
}

func companyLogoBadRequest(message string) *apperrors.AppError {
	return apperrors.BadRequest("некоректний запит").WithDetails(map[string]string{"file": message})
}

func avatarBadRequest(message string) *apperrors.AppError {
	return apperrors.BadRequest("некоректний запит").WithDetails(map[string]string{"file": message})
}

func avatarPublicURL(storedName string) string {
	return "/api/v1/files/avatars/" + storedName
}

func companyLogoPublicURL(storedName string) string {
	return "/api/v1/files/logos/" + storedName
}

func (s *Service) GetAvatarPath(filename string) (string, error) {
	if strings.Contains(filename, "..") || strings.ContainsAny(filename, "/\\") {
		return "", apperrors.Validation("некоректний запит", map[string]string{"filename": "недійсна назва файлу"})
	}

	absPath := filepath.Join(s.storageDir, "avatars", filename)
	cleanBase := filepath.Clean(filepath.Join(s.storageDir, "avatars"))
	cleanPath := filepath.Clean(absPath)
	if !strings.HasPrefix(cleanPath, cleanBase+string(filepath.Separator)) {
		return "", apperrors.Forbidden("доступ заборонено")
	}
	return cleanPath, nil
}

func (s *Service) GetCompanyLogoPath(filename string) (string, error) {
	if strings.Contains(filename, "..") || strings.ContainsAny(filename, "/\\") {
		return "", apperrors.Validation("некоректний запит", map[string]string{"filename": "недійсна назва файлу"})
	}

	absPath := filepath.Join(s.storageDir, "logos", filename)
	cleanBase := filepath.Clean(filepath.Join(s.storageDir, "logos"))
	cleanPath := filepath.Clean(absPath)
	if !strings.HasPrefix(cleanPath, cleanBase+string(filepath.Separator)) {
		return "", apperrors.Forbidden("доступ заборонено")
	}
	return cleanPath, nil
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
