package controllers

import (
	"warehouse-app/model"
	"warehouse-app/services"

	"github.com/gofiber/fiber/v2"
)

type VehicleController struct {
	svc services.VehicleService
}

func NewVehicleController(svc services.VehicleService) *VehicleController {
	return &VehicleController{svc: svc}
}

func (ctrl *VehicleController) GetAll(c *fiber.Ctx) error {
	search := c.Query("search", "")
	list, err := ctrl.svc.GetAll(search)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": list})
}

func (ctrl *VehicleController) GetByID(c *fiber.Ctx) error {
	v, err := ctrl.svc.GetByID(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": v})
}

func (ctrl *VehicleController) Create(c *fiber.Ctx) error {
	req := new(model.CreateVehicleRequest)
	if err := c.BodyParser(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	v, err := ctrl.svc.Create(req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "data": v})
}

func (ctrl *VehicleController) Update(c *fiber.Ctx) error {
	req := new(model.UpdateVehicleRequest)
	if err := c.BodyParser(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	v, err := ctrl.svc.Update(c.Params("id"), req)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": v})
}

func (ctrl *VehicleController) Delete(c *fiber.Ctx) error {
	if err := ctrl.svc.Delete(c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "message": "vehicle berhasil dihapus"})
}
