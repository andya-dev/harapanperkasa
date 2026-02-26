package controllers

import (
	"warehouse-app/model"
	"warehouse-app/services"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
)

type BarangController struct {
	svc services.BarangService
}

func NewBarangController(svc services.BarangService) *BarangController {
	return &BarangController{svc: svc}
}

// GET /api/barang?search=xxx
func (ctrl *BarangController) GetAll(c *fiber.Ctx) error {
	search := c.Query("search", "")
	list, err := ctrl.svc.GetAll(search)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/barang/:id
func (ctrl *BarangController) GetByID(c *fiber.Ctx) error {
	b, err := ctrl.svc.GetByID(c.Params("id"))
	if err != nil {
		return utils.NotFound(c, "barang tidak ditemukan")
	}
	return utils.OK(c, "ok", b)
}

// POST /api/barang
func (ctrl *BarangController) Create(c *fiber.Ctx) error {
	req := new(model.CreateBarangRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	userID := c.Locals("userID").(string)
	b, err := ctrl.svc.Create(req, userID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "barang berhasil ditambahkan", b)
}

// PUT /api/barang/:id
func (ctrl *BarangController) Update(c *fiber.Ctx) error {
	req := new(model.UpdateBarangRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	b, err := ctrl.svc.Update(c.Params("id"), req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang berhasil diupdate", b)
}

// DELETE /api/barang/:id
func (ctrl *BarangController) Delete(c *fiber.Ctx) error {
	if err := ctrl.svc.Delete(c.Params("id")); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang berhasil dihapus", nil)
}

// GET /api/barang/kategori
func (ctrl *BarangController) GetKategori(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetAllKategori()
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// POST /api/barang/kategori
func (ctrl *BarangController) CreateKategori(c *fiber.Ctx) error {
	req := new(model.CreateKategoriRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}
	k, err := ctrl.svc.CreateKategori(req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "kategori berhasil dibuat", k)
}

// GET /api/barang/satuan
func (ctrl *BarangController) GetSatuan(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetAllSatuan()
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/barang/:id/stok
func (ctrl *BarangController) GetStokByBarang(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetStokByBarang(c.Params("id"))
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/gudang/:id/stok  (mounted in gudang route group)
func (ctrl *BarangController) GetStokByGudang(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetStokByGudang(c.Params("id"))
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// POST /api/barang/tambah-stok
func (ctrl *BarangController) TambahStok(c *fiber.Ctx) error {
	req := new(model.TambahStokRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	userID := c.Locals("userID").(string)
	stok, err := ctrl.svc.TambahStok(req, userID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "stok berhasil ditambahkan", stok)
}
