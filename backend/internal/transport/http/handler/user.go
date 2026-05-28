package handler

import (
	"github.com/gofiber/fiber/v2"

	"backend/internal/middleware"
	userusecase "backend/internal/usecase/user"
)

type UserHandler struct {
	usecase userusecase.UseCase
}

func NewUserHandler(usecase userusecase.UseCase) *UserHandler {
	return &UserHandler{usecase: usecase}
}

func (h *UserHandler) Me(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	user, err := h.usecase.GetMe(c.UserContext(), claims.UserID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toUserResponse(*user), nil)
}
