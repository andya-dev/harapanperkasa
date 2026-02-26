package controllers

import (
	"log"
	"warehouse-app/services"

	"github.com/gofiber/fiber/v2"
)

type UploadController struct {
	uploadSvc *services.UploadService
}

func NewUploadController(uploadSvc *services.UploadService) *UploadController {
	if uploadSvc == nil {
		log.Println("[UploadController] WARNING: uploadSvc is nil!")
	} else {
		log.Println("[UploadController] initialized")
	}
	return &UploadController{uploadSvc: uploadSvc}
}

func (ctrl *UploadController) UploadImage(c *fiber.Ctx) error {
	log.Println("[UploadController] UploadImage hit")

	if ctrl.uploadSvc == nil {
		log.Println("[UploadController] ERROR: uploadSvc is nil")
		return fiber.NewError(fiber.StatusInternalServerError, "upload service not initialized")
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		log.Printf("[UploadController] FormFile error: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "image file is required")
	}
	log.Printf("[UploadController] received file | name=%s size=%d", fileHeader.Filename, fileHeader.Size)

	file, err := fileHeader.Open()
	if err != nil {
		log.Printf("[UploadController] failed to open file: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "failed to open file")
	}
	defer file.Close()

	folder := c.FormValue("folder", "/warehouse")
	log.Printf("[UploadController] folder=%s", folder)

	url, err := ctrl.uploadSvc.UploadImage(file, fileHeader, folder)
	if err != nil {
		log.Printf("[UploadController] UploadImage error: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	log.Printf("[UploadController] success | url=%s", url)
	return c.JSON(fiber.Map{
		"success": true,
		"url":     url,
	})
}
