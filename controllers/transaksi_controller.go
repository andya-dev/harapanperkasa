package controllers

import (
	"warehouse-app/model"
	"warehouse-app/services"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
)

type TransaksiController struct {
	svc services.TransaksiService
}

func NewTransaksiController(svc services.TransaksiService) *TransaksiController {
	return &TransaksiController{svc: svc}
}

// ── Supplier ──────────────────────────────────────────────────

// GET /api/supplier
func (ctrl *TransaksiController) GetAllSupplier(c *fiber.Ctx) error {
	list, err := ctrl.svc.GetAllSupplier()
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/supplier/:id
func (ctrl *TransaksiController) GetSupplierByID(c *fiber.Ctx) error {
	s, err := ctrl.svc.GetSupplierByID(c.Params("id"))
	if err != nil {
		return utils.NotFound(c, "supplier tidak ditemukan")
	}
	return utils.OK(c, "ok", s)
}

// POST /api/supplier
func (ctrl *TransaksiController) CreateSupplier(c *fiber.Ctx) error {
	req := new(model.CreateSupplierRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}
	s, err := ctrl.svc.CreateSupplier(req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "supplier berhasil dibuat", s)
}

// ── Barang Masuk ──────────────────────────────────────────────

// GET /api/barang-masuk?gudang_id=xxx&status=draft
func (ctrl *TransaksiController) GetAllBarangMasuk(c *fiber.Ctx) error {
	gudangID := c.Query("gudang_id", "")
	status := c.Query("status", "")
	list, err := ctrl.svc.GetAllBarangMasuk(gudangID, status)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/barang-masuk/:id
func (ctrl *TransaksiController) GetBarangMasukByID(c *fiber.Ctx) error {
	bm, err := ctrl.svc.GetBarangMasukByID(c.Params("id"))
	if err != nil {
		return utils.NotFound(c, "transaksi tidak ditemukan")
	}
	return utils.OK(c, "ok", bm)
}

// POST /api/barang-masuk
func (ctrl *TransaksiController) CreateBarangMasuk(c *fiber.Ctx) error {
	req := new(model.CreateBarangMasukRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	userID := c.Locals("userID").(string)
	bm, err := ctrl.svc.CreateBarangMasuk(req, userID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "barang masuk berhasil dibuat", bm)
}

// PATCH /api/barang-masuk/:id/konfirmasi
func (ctrl *TransaksiController) KonfirmasiBarangMasuk(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	if err := ctrl.svc.KonfirmasiBarangMasuk(c.Params("id"), userID); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang masuk berhasil dikonfirmasi, stok diperbarui", nil)
}

// PATCH /api/barang-masuk/:id/batal
func (ctrl *TransaksiController) BatalBarangMasuk(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	if err := ctrl.svc.BatalBarangMasuk(c.Params("id"), userID); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang masuk berhasil dibatalkan", nil)
}

// ── Barang Keluar ─────────────────────────────────────────────

// GET /api/barang-keluar?gudang_id=xxx&status=draft
func (ctrl *TransaksiController) GetAllBarangKeluar(c *fiber.Ctx) error {
	gudangID := c.Query("gudang_id", "")
	status := c.Query("status", "")
	list, err := ctrl.svc.GetAllBarangKeluar(gudangID, status)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

// GET /api/barang-keluar/:id
func (ctrl *TransaksiController) GetBarangKeluarByID(c *fiber.Ctx) error {
	bk, err := ctrl.svc.GetBarangKeluarByID(c.Params("id"))
	if err != nil {
		return utils.NotFound(c, "transaksi tidak ditemukan")
	}
	return utils.OK(c, "ok", bk)
}

// POST /api/barang-keluar
func (ctrl *TransaksiController) CreateBarangKeluar(c *fiber.Ctx) error {
	req := new(model.CreateBarangKeluarRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid body")
	}
	if msg := utils.ValidateStruct(req); msg != "" {
		return utils.BadRequest(c, msg)
	}

	userID := c.Locals("userID").(string)
	bk, err := ctrl.svc.CreateBarangKeluar(req, userID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, "barang keluar berhasil dibuat", bk)
}

// PATCH /api/barang-keluar/:id/konfirmasi
func (ctrl *TransaksiController) KonfirmasiBarangKeluar(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	if err := ctrl.svc.KonfirmasiBarangKeluar(c.Params("id"), userID); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang keluar berhasil dikonfirmasi, stok diperbarui", nil)
}

// PATCH /api/barang-keluar/:id/batal
func (ctrl *TransaksiController) BatalBarangKeluar(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	if err := ctrl.svc.BatalBarangKeluar(c.Params("id"), userID); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, "barang keluar berhasil dibatalkan", nil)
}

// ── Mutasi Stok ───────────────────────────────────────────────

// GET /api/mutasi?barang_id=xxx&gudang_id=yyy
func (ctrl *TransaksiController) GetMutasiStok(c *fiber.Ctx) error {
	barangID := c.Query("barang_id", "")
	gudangID := c.Query("gudang_id", "")
	if barangID == "" {
		return utils.BadRequest(c, "barang_id wajib diisi")
	}
	list, err := ctrl.svc.GetMutasiStok(barangID, gudangID)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}

func (ctrl *TransaksiController) GetBarangKeluarHistory(c *fiber.Ctx) error {
	filter := model.BarangKeluarHistoryFilter{
		PlatNomor:     c.Query("plat_nomor"),
		Driver:        c.Query("driver"),
		Kategori:      c.Query("kategori"),
		Sparepart:     c.Query("sparepart"),
		QtyMin:        c.Query("qty_min"),
		QtyMax:        c.Query("qty_max"),
		TanggalDari:   c.Query("tanggal_dari"),
		TanggalSampai: c.Query("tanggal_sampai"),
	}

	list, err := ctrl.svc.GetBarangKeluarHistory(filter)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, "ok", list)
}
