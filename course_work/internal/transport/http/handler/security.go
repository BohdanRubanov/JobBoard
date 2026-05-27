package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	securityusecase "course_work/internal/usecase/security"
	"course_work/pkg/validate"
)

type SecurityHandler struct {
	usecase   securityusecase.UseCase
	validator *validate.Validator
}

func NewSecurityHandler(usecase securityusecase.UseCase, validator *validate.Validator) *SecurityHandler {
	return &SecurityHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *SecurityHandler) ListSessions(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	sessions, err := h.usecase.ListSessions(c.UserContext(), claims.UserID, claims.SessionID)
	if err != nil {
		return err
	}

	out := make([]dto.SessionResponse, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, dto.SessionResponse{
			ID:         session.ID.String(),
			UserAgent:  session.UserAgent,
			IPAddress:  session.IPAddress,
			ExpiresAt:  session.ExpiresAt,
			LastUsedAt: session.LastUsedAt,
			CreatedAt:  session.CreatedAt,
			IsCurrent:  session.IsCurrent,
		})
	}

	return respondSuccess(c, fiber.StatusOK, out, nil)
}

func (h *SecurityHandler) RevokeSession(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.Validation("некоректний запит", map[string]string{
			"id": "session id must be a valid UUID",
		})
	}

	if err := h.usecase.RevokeSession(c.UserContext(), claims.UserID, sessionID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "session revoked"}, nil)
}

func (h *SecurityHandler) RevokeOtherSessions(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.RevokeOtherSessions(c.UserContext(), claims.UserID, claims.SessionID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "other sessions revoked"}, nil)
}

func (h *SecurityHandler) ChangePassword(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidate[dto.ChangePasswordRequest](c, h.validator)
	if err != nil {
		return err
	}

	if err := h.usecase.ChangePassword(c.UserContext(), claims.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "password changed"}, nil)
}

func (h *SecurityHandler) GetTwoFactorStatus(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	status, err := h.usecase.GetTwoFactorStatus(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.TwoFactorStatusResponse{
		Enabled:   status.Enabled,
		EnabledAt: status.EnabledAt,
	}, nil)
}

func (h *SecurityHandler) SetupTwoFactor(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	setup, err := h.usecase.SetupTwoFactor(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.TwoFactorSetupResponse{
		OTPAUTHURL: setup.OTPAUTHURL,
		Secret:     setup.Secret,
		Issuer:     setup.Issuer,
		Account:    setup.Account,
	}, nil)
}

func (h *SecurityHandler) EnableTwoFactor(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.TwoFactorCodeRequest](c, h.validator)
	if err != nil {
		return err
	}
	status, err := h.usecase.EnableTwoFactor(c.UserContext(), claims.UserID, req.Code)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.TwoFactorStatusResponse{
		Enabled:   status.Enabled,
		EnabledAt: status.EnabledAt,
	}, nil)
}

func (h *SecurityHandler) DisableTwoFactor(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	req, err := bindAndValidate[dto.TwoFactorCodeRequest](c, h.validator)
	if err != nil {
		return err
	}
	if err := h.usecase.DisableTwoFactor(c.UserContext(), claims.UserID, req.Code); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "two-factor authentication disabled"}, nil)
}
