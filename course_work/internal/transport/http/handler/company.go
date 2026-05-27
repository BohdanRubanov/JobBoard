package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	companyusecase "course_work/internal/usecase/company"
	"course_work/pkg/validate"
)

type CompanyHandler struct {
	usecase   companyusecase.UseCase
	validator *validate.Validator
}

func NewCompanyHandler(usecase companyusecase.UseCase, validator *validate.Validator) *CompanyHandler {
	return &CompanyHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *CompanyHandler) GetMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	company, err := h.usecase.GetMe(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toCompanyResponse(*company), nil)
}

func (h *CompanyHandler) ListPublic(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.PublicCompaniesQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.ListPublic(c.UserContext(), companyusecase.ListInput{
		Query:     req.Query,
		Location:  req.Location,
		Industry:  req.Industry,
		SizeRange: req.SizeRange,
		Limit:     req.Limit,
		Offset:    req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.CompanyResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toCompanyResponse(item))
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *CompanyHandler) GetPublic(c *fiber.Ctx) error {
	companyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	company, err := h.usecase.GetPublic(c.UserContext(), companyID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, toCompanyResponse(*company), nil)
}

func (h *CompanyHandler) UpdateMe(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.UpdateCompanyRequest](c, h.validator)
	if err != nil {
		return err
	}

	company, err := h.usecase.UpdateMe(c.UserContext(), claims.UserID, companyusecase.UpdateInput{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		WebsiteURL:  req.WebsiteURL,
		Industry:    req.Industry,
		SizeRange:   req.SizeRange,
		Country:     req.Country,
		City:        req.City,
		LogoURL:     req.LogoURL,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toCompanyResponse(*company), nil)
}
