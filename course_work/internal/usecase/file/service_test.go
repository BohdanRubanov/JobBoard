package file

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

type fakeFileRepository struct {
	created []*domain.File
}

func (f *fakeFileRepository) Create(_ context.Context, file *domain.File) error {
	file.CreatedAt = time.Now().UTC()
	f.created = append(f.created, file)
	return nil
}

func (f *fakeFileRepository) GetByID(context.Context, uuid.UUID) (*domain.File, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeFileRepository) IsUsedByCompanyApplication(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, errors.New("not implemented")
}

type fakeUserRepository struct {
	avatarUserID uuid.UUID
	avatarFileID *uuid.UUID
	avatarURL    string
}

func (f *fakeUserRepository) Create(context.Context, *domain.User) error {
	return errors.New("not implemented")
}

func (f *fakeUserRepository) GetByEmail(context.Context, string) (*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeUserRepository) GetByID(context.Context, uuid.UUID) (*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeUserRepository) UpdateLastLogin(context.Context, uuid.UUID, time.Time) error {
	return errors.New("not implemented")
}

func (f *fakeUserRepository) UpdatePassword(context.Context, uuid.UUID, string) error {
	return errors.New("not implemented")
}

func (f *fakeUserRepository) SetAvatar(_ context.Context, userID uuid.UUID, fileID *uuid.UUID, avatarURL string) error {
	f.avatarUserID = userID
	f.avatarFileID = fileID
	f.avatarURL = avatarURL
	return nil
}

func (f *fakeUserRepository) MarkEmailVerified(context.Context, uuid.UUID, time.Time) error {
	return errors.New("not implemented")
}

func newCompanyLogoService(t *testing.T, repo *fakeFileRepository) *Service {
	t.Helper()
	return NewService(repo, nil, nil, nil, t.TempDir(), zap.NewNop())
}

func newAvatarService(t *testing.T, repo *fakeFileRepository, users *fakeUserRepository) *Service {
	t.Helper()
	return NewService(repo, users, nil, nil, t.TempDir(), zap.NewNop())
}

func TestNewServiceCreatesUploadRootDirectories(t *testing.T) {
	storageDir := t.TempDir() + "/uploads"

	service := NewService(&fakeFileRepository{}, nil, nil, nil, storageDir, zap.NewNop())

	if !strings.HasPrefix(service.storageDir, "/") {
		t.Fatalf("expected absolute storage dir, got %q", service.storageDir)
	}

	for _, name := range []string{"resumes", "avatars", "logos"} {
		path := service.storageDir + "/" + name
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("expected upload directory %q to exist: %v", path, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %q to be a directory", path)
		}
	}
}

func multipartFileHeader(t *testing.T, filename string, data []byte) *multipart.FileHeader {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(int64(body.Len() + 1024)); err != nil {
		t.Fatalf("parse multipart form: %v", err)
	}

	files := req.MultipartForm.File["file"]
	if len(files) != 1 {
		t.Fatalf("expected one multipart file, got %d", len(files))
	}
	return files[0]
}

func assertAppStatus(t *testing.T, err error, status int) {
	t.Helper()

	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Status != status {
		t.Fatalf("expected status %d, got %d", status, appErr.Status)
	}
}

func TestUploadCompanyLogoFileValidationReturnsBadRequest(t *testing.T) {
	service := newCompanyLogoService(t, &fakeFileRepository{})
	ownerID := uuid.New()
	companyID := uuid.New()

	_, err := service.UploadCompanyLogoFile(context.Background(), ownerID, companyID, nil)
	assertAppStatus(t, err, http.StatusBadRequest)

	tooLarge := &multipart.FileHeader{Filename: "logo.png", Size: maxCompanyLogoSizeBytes + 1}
	_, err = service.UploadCompanyLogoFile(context.Background(), ownerID, companyID, tooLarge)
	assertAppStatus(t, err, http.StatusBadRequest)

	txtHeader := &multipart.FileHeader{Filename: "logo.txt", Size: 12}
	_, err = service.UploadCompanyLogoFile(context.Background(), ownerID, companyID, txtHeader)
	assertAppStatus(t, err, http.StatusBadRequest)

	invalidContent := multipartFileHeader(t, "logo.png", []byte("not an image"))
	_, err = service.UploadCompanyLogoFile(context.Background(), ownerID, companyID, invalidContent)
	assertAppStatus(t, err, http.StatusBadRequest)
}

func TestUploadAvatarValidationReturnsBadRequest(t *testing.T) {
	service := newAvatarService(t, &fakeFileRepository{}, &fakeUserRepository{})
	userID := uuid.New()

	_, err := service.UploadAvatar(context.Background(), userID, nil)
	assertAppStatus(t, err, http.StatusBadRequest)

	tooLarge := &multipart.FileHeader{Filename: "avatar.png", Size: maxAvatarSizeBytes + 1}
	_, err = service.UploadAvatar(context.Background(), userID, tooLarge)
	assertAppStatus(t, err, http.StatusBadRequest)

	txtHeader := &multipart.FileHeader{Filename: "avatar.txt", Size: 12}
	_, err = service.UploadAvatar(context.Background(), userID, txtHeader)
	assertAppStatus(t, err, http.StatusBadRequest)

	invalidContent := multipartFileHeader(t, "avatar.png", []byte("not an image"))
	_, err = service.UploadAvatar(context.Background(), userID, invalidContent)
	assertAppStatus(t, err, http.StatusBadRequest)
}

func TestUploadAvatarStoresFileAndPersistsPublicURL(t *testing.T) {
	repo := &fakeFileRepository{}
	users := &fakeUserRepository{}
	service := newAvatarService(t, repo, users)
	userID := uuid.New()
	png1x1 := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89,
	}

	header := multipartFileHeader(t, "avatar.png", png1x1)
	file, err := service.UploadAvatar(context.Background(), userID, header)
	if err != nil {
		t.Fatalf("upload avatar: %v", err)
	}

	expectedURL := "/api/v1/files/avatars/" + userID.String() + ".png"
	if file.PublicURL != expectedURL {
		t.Fatalf("expected public avatar url %q, got %q", expectedURL, file.PublicURL)
	}
	if strings.Contains(file.PublicURL, service.storageDir) {
		t.Fatalf("avatar URL must not expose storage directory: %q", file.PublicURL)
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected one file record, got %d", len(repo.created))
	}
	record := repo.created[0]
	if record.Purpose != domain.FilePurposeAvatar {
		t.Fatalf("expected avatar purpose, got %q", record.Purpose)
	}
	if users.avatarUserID != userID {
		t.Fatalf("expected avatar user %s, got %s", userID, users.avatarUserID)
	}
	if users.avatarFileID == nil || *users.avatarFileID != record.ID {
		t.Fatalf("expected avatar file id %s, got %v", record.ID, users.avatarFileID)
	}
	if users.avatarURL != file.PublicURL {
		t.Fatalf("expected persisted avatar URL %q, got %q", file.PublicURL, users.avatarURL)
	}
	if _, err := os.Stat(record.StoragePath); err != nil {
		t.Fatalf("stored avatar file not accessible: %v", err)
	}
}

func TestUploadCompanyLogoFileStoresFileAndReturnsPublicURL(t *testing.T) {
	repo := &fakeFileRepository{}
	service := newCompanyLogoService(t, repo)
	ownerID := uuid.New()
	companyID := uuid.New()
	png1x1 := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89,
	}

	header := multipartFileHeader(t, "logo.png", png1x1)
	logoURL, err := service.UploadCompanyLogoFile(context.Background(), ownerID, companyID, header)
	if err != nil {
		t.Fatalf("upload company logo: %v", err)
	}

	expectedLogoURL := "/api/v1/files/logos/" + companyID.String() + ".png"
	if logoURL != expectedLogoURL {
		t.Fatalf("expected public logo url %q, got %q", expectedLogoURL, logoURL)
	}
	if strings.Contains(logoURL, service.storageDir) {
		t.Fatalf("logo URL must not expose storage directory: %q", logoURL)
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected one file record, got %d", len(repo.created))
	}
	record := repo.created[0]
	if record.Purpose != domain.FilePurposeCompanyLogo {
		t.Fatalf("expected company logo purpose, got %q", record.Purpose)
	}
	if record.PublicURL != logoURL {
		t.Fatalf("expected file record public URL %q, got %q", logoURL, record.PublicURL)
	}
	if record.OwnerUserID != ownerID {
		t.Fatalf("expected owner %s, got %s", ownerID, record.OwnerUserID)
	}
	if _, err := os.Stat(record.StoragePath); err != nil {
		t.Fatalf("stored logo file not accessible: %v", err)
	}
}
