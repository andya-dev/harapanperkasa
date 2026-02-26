package controllers

import (
	"strconv"
	"warehouse-app/repository"

	"github.com/gofiber/fiber/v2"
)

type NotificationController struct {
	repo repository.NotificationRepository
}

func NewNotificationController(repo repository.NotificationRepository) *NotificationController {
	return &NotificationController{repo: repo}
}

func (ctrl *NotificationController) GetMyNotifications(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	list, err := ctrl.repo.FindByUserID(userID, limit, offset)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	unread, _ := ctrl.repo.CountUnread(userID)

	return c.JSON(fiber.Map{
		"success":      true,
		"data":         list,
		"unread_count": unread,
	})
}

func (ctrl *NotificationController) MarkAsRead(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	id := c.Params("id")

	if err := ctrl.repo.MarkAsRead(id, userID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{"success": true})
}

func (ctrl *NotificationController) MarkAllAsRead(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	if err := ctrl.repo.MarkAllAsRead(userID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{"success": true})
}
