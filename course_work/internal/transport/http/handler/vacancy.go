package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	vacancyusecase "course_work/internal/usecase/vacancy"
	"course_work/pkg/validate"
)

type VacancyHandler struct {
	usecase   vacancyusecase.UseCase
	validator *validate.Validator
}

func NewVacancyHandler(usecase vacancyusecase.UseCase, validator *validate.Validator) *VacancyHandler {
	return &VacancyHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *VacancyHandler) ListRecruiterVacancies(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidateQuery[dto.RecruiterVacancyListQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.ListRecruiterVacancies(c.UserContext(), claims.UserID, claims.Role, vacancyusecase.RecruiterListInput{
		Status: req.Status,
		Sort:   req.Sort,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.VacancySummaryResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toVacancySummaryResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *VacancyHandler) GetRecruiterVacancy(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	detail, err := h.usecase.GetRecruiterVacancy(c.UserContext(), claims.UserID, claims.Role, vacancyID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toVacancyDetailResponse(*detail), nil)
}

func (h *VacancyHandler) Create(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.CreateVacancyRequest](c, h.validator)
	if err != nil {
		return err
	}

	detail, err := h.usecase.Create(c.UserContext(), claims.UserID, claims.Role, vacancyusecase.CreateInput{
		Title:          req.Title,
		Department:     req.Department,
		EmploymentType: req.EmploymentType,
		WorkplaceType:  req.WorkplaceType,
		SeniorityLevel: req.SeniorityLevel,
		City:           req.City,
		Country:        req.Country,
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		SalaryCurrency: req.SalaryCurrency,
		Description:    req.Description,
		Requirements:   req.Requirements,
		Benefits:       req.Benefits,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toVacancyDetailResponse(*detail), nil)
}

func (h *VacancyHandler) Update(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.UpdateVacancyRequest](c, h.validator)
	if err != nil {
		return err
	}

	detail, err := h.usecase.Update(c.UserContext(), claims.UserID, claims.Role, vacancyID, vacancyusecase.UpdateInput{
		Title:          req.Title,
		Department:     req.Department,
		EmploymentType: req.EmploymentType,
		WorkplaceType:  req.WorkplaceType,
		SeniorityLevel: req.SeniorityLevel,
		City:           req.City,
		Country:        req.Country,
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		SalaryCurrency: req.SalaryCurrency,
		Description:    req.Description,
		Requirements:   req.Requirements,
		Benefits:       req.Benefits,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toVacancyDetailResponse(*detail), nil)
}

func (h *VacancyHandler) Publish(c *fiber.Ctx) error {
	return h.transition(c, "publish")
}

func (h *VacancyHandler) Close(c *fiber.Ctx) error {
	return h.transition(c, "close")
}

func (h *VacancyHandler) Archive(c *fiber.Ctx) error {
	return h.transition(c, "archive")
}

func (h *VacancyHandler) ListPublicVacancies(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.PublicVacancyListQuery](c, h.validator)
	if err != nil {
		return err
	}

	var companyID *uuid.UUID
	if req.CompanyID != "" {
		parsed, err := uuid.Parse(req.CompanyID)
		if err != nil {
			return apperrors.Validation("некоректний запит", map[string]string{
				"company_id": "company_id must be a valid UUID",
			})
		}
		companyID = &parsed
	}

	result, err := h.usecase.ListPublicVacancies(c.UserContext(), vacancyusecase.PublicListInput{
		Query:          req.Query,
		City:           req.City,
		Country:        req.Country,
		EmploymentType: req.EmploymentType,
		WorkplaceType:  req.WorkplaceType,
		SeniorityLevel: req.SeniorityLevel,
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		CompanyID:      companyID,
		Category:       req.Category,
		Sort:           req.Sort,
		Limit:          req.Limit,
		Offset:         req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.VacancySummaryResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toVacancySummaryResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *VacancyHandler) GetPublicVacancy(c *fiber.Ctx) error {
	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	detail, err := h.usecase.GetPublicVacancy(c.UserContext(), vacancyID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toVacancyDetailResponse(*detail), nil)
}

func (h *VacancyHandler) GetHomeStats(c *fiber.Ctx) error {
	stats, err := h.usecase.GetHomeStats(c.UserContext())
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.HomeStatsResponse{
		PublishedRoles:   stats.PublishedRoles,
		CompaniesHiring:  stats.CompaniesHiring,
		SalaryBenchmarks: stats.SalaryBenchmarks,
	}, nil)
}

func (h *VacancyHandler) GetCategoryStats(c *fiber.Ctx) error {
	items, err := h.usecase.ListCategoryStats(c.UserContext())
	if err != nil {
		return err
	}

	out := make([]dto.CategoryStatResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toCategoryStatResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *VacancyHandler) ListSalaryInsights(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.SalaryInsightsQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.ListSalaryInsights(c.UserContext(), vacancyusecase.SalaryInsightInput{
		Query:          req.Query,
		Location:       req.Location,
		SeniorityLevel: req.SeniorityLevel,
		WorkplaceType:  req.WorkplaceType,
		Limit:          req.Limit,
		Offset:         req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.SalaryInsightResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toSalaryInsightResponse(item))
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *VacancyHandler) transition(c *fiber.Ctx, action string) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	var detail *dto.VacancyDetailResponse
	switch action {
	case "publish":
		result, err := h.usecase.Publish(c.UserContext(), claims.UserID, claims.Role, vacancyID)
		if err != nil {
			return err
		}
		resp := toVacancyDetailResponse(*result)
		detail = &resp
	case "close":
		result, err := h.usecase.Close(c.UserContext(), claims.UserID, claims.Role, vacancyID)
		if err != nil {
			return err
		}
		resp := toVacancyDetailResponse(*result)
		detail = &resp
	case "archive":
		result, err := h.usecase.Archive(c.UserContext(), claims.UserID, claims.Role, vacancyID)
		if err != nil {
			return err
		}
		resp := toVacancyDetailResponse(*result)
		detail = &resp
	default:
		return apperrors.Internal("unsupported vacancy transition")
	}

	return respondSuccess(c, fiber.StatusOK, detail, nil)
}
