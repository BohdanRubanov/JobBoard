package handler

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	applicationusecase "course_work/internal/usecase/application"
	"course_work/pkg/validate"
)

type ApplicationHandler struct {
	usecase   applicationusecase.UseCase
	validator *validate.Validator
}

func NewApplicationHandler(usecase applicationusecase.UseCase, validator *validate.Validator) *ApplicationHandler {
	return &ApplicationHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *ApplicationHandler) Apply(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	req, err := bindOptionalAndValidate[dto.ApplyRequest](c, h.validator)
	if err != nil {
		return err
	}

	var resumeFileID *uuid.UUID
	if req.ResumeFileID != "" {
		parsed, err := uuid.Parse(req.ResumeFileID)
		if err != nil {
			return apperrors.Validation("некоректний запит", map[string]string{
				"resume_file_id": "resume_file_id must be a valid UUID",
			})
		}
		resumeFileID = &parsed
	}

	detail, err := h.usecase.Apply(c.UserContext(), claims.UserID, claims.Role, vacancyID, applicationusecase.ApplyInput{
		ResumeFileID: resumeFileID,
		CoverLetter:  req.CoverLetter,
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) ListMyApplications(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidateQuery[dto.CandidateApplicationsQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.ListMyApplications(c.UserContext(), claims.UserID, claims.Role, applicationusecase.CandidateListInput{
		Status: req.Status,
		Stage:  req.Stage,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.ApplicationSummaryResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toApplicationSummaryResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *ApplicationHandler) GetApplication(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	result, err := h.usecase.GetMyApplication(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*result), nil)
}

func (h *ApplicationHandler) Withdraw(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	detail, err := h.usecase.Withdraw(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) ListApplicants(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	req, err := bindAndValidateQuery[dto.ApplicantsQuery](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.ListApplicants(c.UserContext(), claims.UserID, claims.Role, vacancyID, applicationusecase.ApplicantListInput{
		Query:  req.Query,
		Stage:  req.Stage,
		Status: req.Status,
		Sort:   req.Sort,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.ApplicantSummaryResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toApplicantSummaryResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.ListMetaResponse{
		Limit:      result.Limit,
		Offset:     result.Offset,
		Returned:   len(out),
		NextOffset: result.NextOffset,
	})
}

func (h *ApplicationHandler) ExportApplicantsCSV(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	data, filename, err := h.usecase.ExportApplicantsCSV(c.UserContext(), claims.UserID, claims.Role, vacancyID)
	if err != nil {
		return err
	}

	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="%s"`, filename))
	return c.Send(data)
}

func (h *ApplicationHandler) GetRecruiterApplication(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	detail, err := h.usecase.GetRecruiterApplication(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) ChangeStage(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.UpdateApplicationStageRequest](c, h.validator)
	if err != nil {
		return err
	}

	detail, err := h.usecase.ChangeStage(c.UserContext(), claims.UserID, claims.Role, applicationID, req.Stage)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) Reject(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	if len(c.Body()) > 0 {
		if _, err := bindAndValidate[dto.RejectApplicationRequest](c, h.validator); err != nil {
			return err
		}
	}

	detail, err := h.usecase.Reject(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) Hire(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	if len(c.Body()) > 0 {
		if _, err := bindAndValidate[dto.HireApplicationRequest](c, h.validator); err != nil {
			return err
		}
	}

	detail, err := h.usecase.Hire(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toApplicationDetailResponse(*detail), nil)
}

func (h *ApplicationHandler) ScheduleInterview(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.ScheduleInterviewRequest](c, h.validator)
	if err != nil {
		return err
	}

	interview, err := h.usecase.ScheduleInterview(c.UserContext(), claims.UserID, claims.Role, applicationID, applicationusecase.InterviewInput{
		ScheduledAt:     req.ScheduledAt,
		DurationMinutes: req.DurationMinutes,
		Location:        req.Location,
		MeetingURL:      req.MeetingURL,
		Notes:           req.Notes,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusCreated, toInterviewResponse(*interview), nil)
}

func (h *ApplicationHandler) ListInterviews(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	applicationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	items, err := h.usecase.ListInterviews(c.UserContext(), claims.UserID, claims.Role, applicationID)
	if err != nil {
		return err
	}
	out := make([]dto.InterviewResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toInterviewResponse(item))
	}
	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *ApplicationHandler) UpdateInterview(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	interviewID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.UpdateInterviewRequest](c, h.validator)
	if err != nil {
		return err
	}
	interview, err := h.usecase.UpdateInterview(c.UserContext(), claims.UserID, claims.Role, interviewID, applicationusecase.UpdateInterviewInput{
		ScheduledAt:     req.ScheduledAt,
		DurationMinutes: req.DurationMinutes,
		Location:        req.Location,
		MeetingURL:      req.MeetingURL,
		Notes:           req.Notes,
		Status:          req.Status,
	})
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, toInterviewResponse(*interview), nil)
}

func (h *ApplicationHandler) CancelInterview(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	interviewID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	interview, err := h.usecase.CancelInterview(c.UserContext(), claims.UserID, claims.Role, interviewID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, toInterviewResponse(*interview), nil)
}
