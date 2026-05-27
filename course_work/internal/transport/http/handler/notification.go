package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	notificationusecase "course_work/internal/usecase/notification"
	"course_work/pkg/validate"
)

type NotificationHandler struct {
	usecase   notificationusecase.UseCase
	validator *validate.Validator
}

func NewNotificationHandler(usecase notificationusecase.UseCase, validator *validate.Validator) *NotificationHandler {
	return &NotificationHandler{
		usecase:   usecase,
		validator: validator,
	}
}

func (h *NotificationHandler) List(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	req, err := bindAndValidateQuery[dto.NotificationsQuery](c, h.validator)
	if err != nil {
		return err
	}

	var isRead *bool
	if req.IsRead != "" {
		parsed, err := strconv.ParseBool(req.IsRead)
		if err != nil {
			return err
		}
		isRead = &parsed
	}

	result, err := h.usecase.List(c.UserContext(), claims.UserID, notificationusecase.ListInput{
		IsRead: isRead,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}

	out := make([]dto.NotificationResponse, 0, len(result.Items))
	for _, item := range result.Items {
		out = append(out, toNotificationResponse(item))
	}

	return respondSuccess(c, fiber.StatusOK, out, dto.NotificationsMetaResponse{
		Limit:       result.Limit,
		Offset:      result.Offset,
		Returned:    len(out),
		NextOffset:  result.NextOffset,
		UnreadCount: result.UnreadCount,
	})
}

func (h *NotificationHandler) MarkRead(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	notificationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	notification, err := h.usecase.MarkRead(c.UserContext(), claims.UserID, notificationID)
	if err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, toNotificationResponse(*notification), nil)
}

func (h *NotificationHandler) MarkAllRead(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	if err := h.usecase.MarkAllRead(c.UserContext(), claims.UserID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "notifications marked read"}, nil)
}

func (h *NotificationHandler) Delete(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}

	notificationID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.usecase.Delete(c.UserContext(), claims.UserID, notificationID); err != nil {
		return err
	}

	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "notification deleted"}, nil)
}
