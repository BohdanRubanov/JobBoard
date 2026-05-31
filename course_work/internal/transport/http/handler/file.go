package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/apperrors"
	"course_work/internal/middleware"
	fileusecase "course_work/internal/usecase/file"
)

type FileHandler struct {
	usecase fileusecase.UseCase
}

func NewFileHandler(usecase fileusecase.UseCase) *FileHandler {
	return &FileHandler{usecase: usecase}
}

func (h *FileHandler) Upload(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	header, err := c.FormFile("file")
	if err != nil {
		return apperrors.Validation("некоректний запит", map[string]string{"file": "файл резюме є обов'язковим"})
	}

	file, err := h.usecase.UploadResume(c.UserContext(), claims.UserID, claims.Role, header)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toFileResponse(*file), nil)
}

func (h *FileHandler) UploadAvatar(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	header, err := c.FormFile("file")
	if err != nil {
		return apperrors.BadRequest("некоректний запит").WithDetails(map[string]string{"file": "зображення аватара є обов'язковим"})
	}

	file, err := h.usecase.UploadAvatar(c.UserContext(), claims.UserID, header)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toFileResponse(*file), nil)
}

func (h *FileHandler) DeleteAvatar(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.DeleteAvatar(c.UserContext(), claims.UserID); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *FileHandler) ServeAvatar(c *fiber.Ctx) error {
	filename := c.Params("filename")

	path, err := h.usecase.GetAvatarPath(filename)
	if err != nil {
		return err
	}

	return c.SendFile(path)
}

func (h *FileHandler) ServeCompanyLogo(c *fiber.Ctx) error {
	filename := c.Params("filename")

	path, err := h.usecase.GetCompanyLogoPath(filename)
	if err != nil {
		return err
	}

	return c.SendFile(path)
}

func (h *FileHandler) Download(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	fileID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	file, err := h.usecase.GetDownload(c.UserContext(), claims.UserID, claims.Role, fileID)
	if err != nil {
		return err
	}

	c.Set(fiber.HeaderContentType, file.MimeType)
	return c.Download(file.StoragePath, file.OriginalName)
}
