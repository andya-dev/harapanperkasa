package routes

import (
	"warehouse-app/config"
	"warehouse-app/controllers"
	"warehouse-app/middlewares"

	"github.com/gofiber/fiber/v2"

	gows "github.com/gofiber/websocket/v2"
)

const (
	RoleOwner          = 1
	RoleHeadWarehouse  = 2
	RoleAdminWarehouse = 3
)

type Router struct {
	app           *fiber.App
	cfg           *config.Config
	authCtrl      *controllers.AuthController
	gudangCtrl    *controllers.GudangController
	barangCtrl    *controllers.BarangController
	transaksiCtrl *controllers.TransaksiController
	uploadCtrl    *controllers.UploadController
	wsCtrl        *controllers.WebSocketController
	notifCtrl     *controllers.NotificationController
	vehicleCtrl   *controllers.VehicleController
}

func NewRouter(
	app *fiber.App,
	cfg *config.Config,
	authCtrl *controllers.AuthController,
	gudangCtrl *controllers.GudangController,
	barangCtrl *controllers.BarangController,
	transaksiCtrl *controllers.TransaksiController,
	uploadCtrl *controllers.UploadController,
	wsCtrl *controllers.WebSocketController,
	notifCtrl *controllers.NotificationController,
	vehicleCtrl *controllers.VehicleController,

) *Router {
	return &Router{
		app:           app,
		cfg:           cfg,
		authCtrl:      authCtrl,
		gudangCtrl:    gudangCtrl,
		barangCtrl:    barangCtrl,
		transaksiCtrl: transaksiCtrl,
		uploadCtrl:    uploadCtrl,
		wsCtrl:        wsCtrl,
		notifCtrl:     notifCtrl,
		vehicleCtrl:   vehicleCtrl,
	}
}

func (r *Router) Setup() {

	r.app.Get("/ws", r.wsCtrl.Upgrade, gows.New(r.wsCtrl.Handle))

	api := r.app.Group("/api")

	// ── Auth public ───────────────────────────────────────────
	auth := api.Group("/auth")
	auth.Post("/register", r.authCtrl.Register)
	auth.Post("/login", r.authCtrl.Login)
	auth.Post("/refresh", r.authCtrl.RefreshToken)

	// ── Auth protected ────────────────────────────────────────
	authP := api.Group("/auth", middlewares.VerifyUser(r.cfg))
	authP.Get("/me", r.authCtrl.Me)
	authP.Post("/logout", r.authCtrl.Logout)

	// ── All authenticated routes ──────────────────────────────
	verified := api.Group("", middlewares.VerifyUser(r.cfg))

	// ── Gudang (Owner + Head Warehouse) ───────────────────────
	gudang := verified.Group("/gudang", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	gudang.Get("/", r.gudangCtrl.GetAll)
	gudang.Get("/:id", r.gudangCtrl.GetByID)
	gudang.Get("/:id/stok", r.barangCtrl.GetStokByGudang)
	gudang.Post("/", r.gudangCtrl.Create)
	gudang.Put("/:id", r.gudangCtrl.Update)
	gudang.Delete("/:id", r.gudangCtrl.Delete)

	// ── Barang ────────────────────────────────────────────────
	barangRead := verified.Group("/barang")
	barangRead.Get("/", r.barangCtrl.GetAll)
	barangRead.Get("/kategori", r.barangCtrl.GetKategori)
	barangRead.Get("/satuan", r.barangCtrl.GetSatuan)
	barangRead.Get("/:id", r.barangCtrl.GetByID)
	barangRead.Get("/:id/stok", r.barangCtrl.GetStokByBarang)

	barangWrite := verified.Group("/barang", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	barangWrite.Post("/", r.barangCtrl.Create)
	barangWrite.Post("/kategori", r.barangCtrl.CreateKategori)
	barangWrite.Post("/tambah-stok", r.barangCtrl.TambahStok)
	barangWrite.Put("/:id", r.barangCtrl.Update)
	barangWrite.Delete("/:id", r.barangCtrl.Delete)

	// ── Supplier ──────────────────────────────────────────────
	supplier := verified.Group("/supplier", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	supplier.Get("/", r.transaksiCtrl.GetAllSupplier)
	supplier.Get("/:id", r.transaksiCtrl.GetSupplierByID)
	supplier.Post("/", r.transaksiCtrl.CreateSupplier)

	// ── Barang Masuk ──────────────────────────────────────────
	masuk := verified.Group("/barang-masuk")
	masuk.Get("/", r.transaksiCtrl.GetAllBarangMasuk)
	masuk.Get("/:id", r.transaksiCtrl.GetBarangMasukByID)
	masuk.Post("/", r.transaksiCtrl.CreateBarangMasuk)

	masukKonfirmasi := verified.Group("/barang-masuk", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	masukKonfirmasi.Patch("/:id/konfirmasi", r.transaksiCtrl.KonfirmasiBarangMasuk)
	masukKonfirmasi.Patch("/:id/batal", r.transaksiCtrl.BatalBarangMasuk)

	// ── Barang Keluar ─────────────────────────────────────────
	keluar := verified.Group("/barang-keluar")
	keluar.Get("/", r.transaksiCtrl.GetAllBarangKeluar)
	keluar.Get("/history", r.transaksiCtrl.GetBarangKeluarHistory)

	keluar.Get("/:id", r.transaksiCtrl.GetBarangKeluarByID)
	keluar.Post("/", r.transaksiCtrl.CreateBarangKeluar)

	keluarKonfirmasi := verified.Group("/barang-keluar", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	keluarKonfirmasi.Patch("/:id/konfirmasi", r.transaksiCtrl.KonfirmasiBarangKeluar)
	keluarKonfirmasi.Patch("/:id/batal", r.transaksiCtrl.BatalBarangKeluar)

	// ── Mutasi Stok ───────────────────────────────────────────
	verified.Get("/mutasi", r.transaksiCtrl.GetMutasiStok)

	// ── Upload Photo ───────────────────────────────────────────
	verified.Post("/upload", r.uploadCtrl.UploadImage)

	// ── Notifications ───────────────────────────────────────────
	notif := verified.Group("/notifications")
	notif.Get("/", r.notifCtrl.GetMyNotifications)
	notif.Patch("/:id/read", r.notifCtrl.MarkAsRead)
	notif.Patch("/read-all", r.notifCtrl.MarkAllAsRead)

	vehicle := verified.Group("/vehicles")
	vehicle.Get("/", r.vehicleCtrl.GetAll)
	vehicle.Get("/:id", r.vehicleCtrl.GetByID)

	// ── Vehicle ───────────────────────────────────────────
	vehicleAdmin := verified.Group("/vehicles", middlewares.RequireRole(RoleOwner, RoleHeadWarehouse))
	vehicleAdmin.Post("/", r.vehicleCtrl.Create)
	vehicleAdmin.Put("/:id", r.vehicleCtrl.Update)
	vehicleAdmin.Delete("/:id", r.vehicleCtrl.Delete)
}
