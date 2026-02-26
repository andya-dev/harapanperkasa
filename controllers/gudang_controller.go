package controllers

import (
	"warehouse-app/model"
	"warehouse-app/services"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
)

type GudangController struct {
	svc services.GudangService
}

func NewGudangController(svc services.GudangService) *GudangController {
	return &GudangController{svc: svc}
}

// GET /api/gudang
func (ctrl *GudangController) GetAll(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetAll()
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/gudang/:id
func (ctrl *GudangController) GetByID(c *fiber.Ctx) error {
	g, err := ctrl.svc.GetByID(c.Params("id"))
	if err != nil {
		return utils.NotFound(c, "gudang tidak ditemukan")
	}
	return utils.OK(c, "ok", g)
}

// POST /api/gudang
func (ctrl *GudangController) Create(c *fiber.Ctx) error {
	req := new(model.CreateGudangRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	userID := c.Locals("userID").(string)
	g, err := ctrl.svc.Create(req, userID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "gudang berhasil dibuat", g)
}

// PUT /api/gudang/:id
func (ctrl *GudangController) Update(c *fiber.Ctx) error {
	req := new(model.UpdateGudangRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	g, err := ctrl.svc.Update(c.Params("id"), req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "gudang berhasil diupdate", g)
}

// DELETE /api/gudang/:id
func (ctrl *GudangController) Delete(c *fiber.Ctx) error {
	if err := ctrl.svc.Delete(c.Params("id")); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "gudang berhasil dihapus", nil)
}
