package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	savedjobusecase "course_work/internal/usecase/savedjob"
	"course_work/pkg/validate"
)

type SavedJobHandler struct {
	usecase   savedjobusecase.UseCase
	validator *validate.Validator
}

func NewSavedJobHandler(usecase savedjobusecase.UseCase, validator *validate.Validator) *SavedJobHandler {
	return &SavedJobHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *SavedJobHandler) List(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidateQuery[dto.SavedJobsQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.List(c.UserContext(), claims.UserID, claims.Role, savedjobusecase.ListInput{
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.SavedJobResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toSavedJobResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *SavedJobHandler) Save(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.SaveJobRequest](c, h.validator)
	if err != nil {
		return err
	}

	vacancyID, err := uuid.Parse(req.VacancyID)
	if err != nil {
		return apperrors.Validation("некоректний запит", map[string]string{
			"vacancy_id": "vacancy_id must be a valid UUID",
		})
	}

	savedJob, err := h.usecase.Save(c.UserContext(), claims.UserID, claims.Role, vacancyID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toSavedJobResponse(*savedJob), nil)
}

func (h *SavedJobHandler) Unsave(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "vacancy_id")
	if err != nil {
		return err
	}

	if err := h.usecase.Unsave(c.UserContext(), claims.UserID, claims.Role, vacancyID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "saved job removed"}, nil)
}
