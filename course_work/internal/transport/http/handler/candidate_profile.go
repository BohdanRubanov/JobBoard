package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	candidateusecase "course_work/internal/usecase/profile/candidate"
	"course_work/pkg/validate"
)

type CandidateProfileHandler struct {
	usecase   candidateusecase.UseCase
	validator *validate.Validator
}

func NewCandidateProfileHandler(usecase candidateusecase.UseCase, validator *validate.Validator) *CandidateProfileHandler {
	return &CandidateProfileHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *CandidateProfileHandler) GetMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	profile, err := h.usecase.GetMe(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toCandidateProfileResponse(*profile), nil)
}

func (h *CandidateProfileHandler) UpdateMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.UpdateCandidateProfileRequest](c, h.validator)
	if err != nil {
		return err
	}

	profile, err := h.usecase.UpdateMe(c.UserContext(), claims.UserID, candidateusecase.UpdateInput{
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Headline:          req.Headline,
		Bio:               req.Bio,
		Phone:             req.Phone,
		City:              req.City,
		Country:           req.Country,
		CurrentTitle:      req.CurrentTitle,
		YearsExperience:   req.YearsExperience,
		ExpectedSalaryMin: req.ExpectedSalaryMin,
		ExpectedSalaryMax: req.ExpectedSalaryMax,
		SalaryCurrency:    req.SalaryCurrency,
		LinkedInURL:       req.LinkedInURL,
		PortfolioURL:      req.PortfolioURL,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toCandidateProfileResponse(*profile), nil)
}

func (h *CandidateProfileHandler) ListSkills(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	items, err := h.usecase.ListSkills(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}

	out := make([]dto.CandidateSkillResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toCandidateSkillResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *CandidateProfileHandler) CreateSkill(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.CandidateSkillRequest](c, h.validator)
	if err != nil {
		return err
	}

	item, err := h.usecase.CreateSkill(c.UserContext(), claims.UserID, candidateusecase.SkillInput{Name: req.Name})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toCandidateSkillResponse(*item), nil)
}

func (h *CandidateProfileHandler) DeleteSkill(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteSkill(c.UserContext(), claims.UserID, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *CandidateProfileHandler) ListExperience(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	items, err := h.usecase.ListExperience(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}
	out := make([]dto.CandidateExperienceResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toCandidateExperienceResponse(item))
	}
	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *CandidateProfileHandler) CreateExperience(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.CandidateExperienceRequest](c, h.validator)
	if err != nil {
		return err
	}
	item, err := h.usecase.CreateExperience(c.UserContext(), claims.UserID, candidateusecase.ExperienceInput{
		Title: req.Title, Company: req.Company, StartDate: req.StartDate, EndDate: req.EndDate, Description: req.Description,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusCreated, toCandidateExperienceResponse(*item), nil)
}

func (h *CandidateProfileHandler) UpdateExperience(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.CandidateExperienceRequest](c, h.validator)
	if err != nil {
		return err
	}
	item, err := h.usecase.UpdateExperience(c.UserContext(), claims.UserID, id, candidateusecase.ExperienceInput{
		Title: req.Title, Company: req.Company, StartDate: req.StartDate, EndDate: req.EndDate, Description: req.Description,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, toCandidateExperienceResponse(*item), nil)
}

func (h *CandidateProfileHandler) DeleteExperience(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteExperience(c.UserContext(), claims.UserID, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *CandidateProfileHandler) ListEducation(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	items, err := h.usecase.ListEducation(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}
	out := make([]dto.CandidateEducationResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toCandidateEducationResponse(item))
	}
	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *CandidateProfileHandler) CreateEducation(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.CandidateEducationRequest](c, h.validator)
	if err != nil {
		return err
	}
	item, err := h.usecase.CreateEducation(c.UserContext(), claims.UserID, candidateusecase.EducationInput{
		Institution: req.Institution, Degree: req.Degree, FieldOfStudy: req.FieldOfStudy, StartYear: req.StartYear, EndYear: req.EndYear,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusCreated, toCandidateEducationResponse(*item), nil)
}

func (h *CandidateProfileHandler) UpdateEducation(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.CandidateEducationRequest](c, h.validator)
	if err != nil {
		return err
	}
	item, err := h.usecase.UpdateEducation(c.UserContext(), claims.UserID, id, candidateusecase.EducationInput{
		Institution: req.Institution, Degree: req.Degree, FieldOfStudy: req.FieldOfStudy, StartYear: req.StartYear, EndYear: req.EndYear,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, toCandidateEducationResponse(*item), nil)
}

func (h *CandidateProfileHandler) DeleteEducation(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteEducation(c.UserContext(), claims.UserID, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
