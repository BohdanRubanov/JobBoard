package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	recruiterusecase "course_work/internal/usecase/profile/recruiter"
	"course_work/pkg/validate"
)

type RecruiterProfileHandler struct {
	usecase   recruiterusecase.UseCase
	validator *validate.Validator
}

func NewRecruiterProfileHandler(usecase recruiterusecase.UseCase, validator *validate.Validator) *RecruiterProfileHandler {
	return &RecruiterProfileHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *RecruiterProfileHandler) GetMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	profile, err := h.usecase.GetMe(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toRecruiterProfileResponse(*profile), nil)
}

func (h *RecruiterProfileHandler) UpdateMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.UpdateRecruiterProfileRequest](c, h.validator)
	if err != nil {
		return err
	}

	profile, err := h.usecase.UpdateMe(c.UserContext(), claims.UserID, recruiterusecase.UpdateInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		JobTitle:  req.JobTitle,
		Phone:     req.Phone,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toRecruiterProfileResponse(*profile), nil)
}
