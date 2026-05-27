package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	authusecase "course_work/internal/usecase/auth"
	"course_work/pkg/validate"
)

type AuthHandler struct {
	usecase   authusecase.UseCase
	validator *validate.Validator
}

func NewAuthHandler(usecase authusecase.UseCase, validator *validate.Validator) *AuthHandler {
	return &AuthHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.RegisterRequest](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.Register(c.UserContext(), authusecase.RegisterInput{
		Email:       req.Email,
		Password:    req.Password,
		Role:        req.Role,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		CompanyName: req.CompanyName,
		UserAgent:   c.Get(fiber.HeaderUserAgent),
		IPAddress:   c.IP(),
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusCreated, dto.AuthResponse{
		User:   toUserResponse(result.User),
		Tokens: toTokensResponse(result.Tokens),
	}, nil)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.LoginRequest](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.Login(c.UserContext(), authusecase.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		UserAgent: c.Get(fiber.HeaderUserAgent),
		IPAddress: c.IP(),
	})
	if err != nil {
		return err
	}

	if result.Requires2FA {
		return respondSuccess(c, fiber.StatusOK, dto.LoginResponse{
			User:        toUserResponse(result.User),
			Requires2FA: true,
			TempToken:   result.TempToken,
		}, nil)
	}

	tokens := toTokensResponse(result.Tokens)
	return respondSuccess(c, fiber.StatusOK, dto.LoginResponse{
		User:   toUserResponse(result.User),
		Tokens: &tokens,
	}, nil)
}

func (h *AuthHandler) Google(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.GoogleAuthRequest](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.LoginWithGoogle(c.UserContext(), authusecase.GoogleLoginInput{
		Credential: req.Credential,
		Role:       req.Role,
		UserAgent:  c.Get(fiber.HeaderUserAgent),
		IPAddress:  c.IP(),
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.AuthResponse{
		User:   toUserResponse(result.User),
		Tokens: toTokensResponse(result.Tokens),
	}, nil)
}

func (h *AuthHandler) VerifyTwoFactor(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.VerifyTwoFactorLoginRequest](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.VerifyTwoFactorLogin(c.UserContext(), authusecase.VerifyTwoFactorInput{
		TempToken: req.TempToken,
		Code:      req.Code,
		UserAgent: c.Get(fiber.HeaderUserAgent),
		IPAddress: c.IP(),
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.AuthResponse{
		User:   toUserResponse(result.User),
		Tokens: toTokensResponse(result.Tokens),
	}, nil)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.RefreshRequest](c, h.validator)
	if err != nil {
		return err
	}

	result, err := h.usecase.Refresh(c.UserContext(), authusecase.RefreshInput{
		RefreshToken: req.RefreshToken,
		UserAgent:    c.Get(fiber.HeaderUserAgent),
		IPAddress:    c.IP(),
	})
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.RefreshResponse{
		Tokens: toTokensResponse(*result),
	}, nil)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.Logout(c.UserContext(), authusecase.LogoutInput{
		UserID:    claims.UserID,
		SessionID: claims.SessionID,
	}); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "logged out"}, nil)
}

func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.LogoutAll(c.UserContext(), claims.UserID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "all sessions logged out"}, nil)
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.ForgotPasswordRequest](c, h.validator)
	if err != nil {
		return err
	}

	if err := h.usecase.ForgotPassword(c.UserContext(), authusecase.ForgotPasswordInput{
		Email: req.Email,
	}); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusAccepted, dto.MessageResponse{Message: "password reset request accepted"}, nil)
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.ResetPasswordRequest](c, h.validator)
	if err != nil {
		return err
	}

	if err := h.usecase.ResetPassword(c.UserContext(), authusecase.ResetPasswordInput{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "password reset"}, nil)
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	req, err := bindAndValidate[dto.VerifyEmailRequest](c, h.validator)
	if err != nil {
		return err
	}

	if err := h.usecase.VerifyEmail(c.UserContext(), authusecase.VerifyEmailInput{
		Token: req.Token,
	}); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "email verified"}, nil)
}

func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.ResendVerification(c.UserContext(), authusecase.ResendVerificationInput{
		UserID: claims.UserID,
	}); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusAccepted, dto.MessageResponse{Message: "verification email queued"}, nil)
}
