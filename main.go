package main

import (
	"log"
	"os"

	"warehouse-app/config"
	"warehouse-app/controllers"
	"warehouse-app/lib"
	"warehouse-app/repository"
	"warehouse-app/routes"
	"warehouse-app/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from environment")
	}

	cfg := config.Load()
	db := lib.NewDatabase(cfg)
	hub := lib.NewHub()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	gudangRepo := repository.NewGudangRepository(db)
	barangRepo := repository.NewBarangRepository(db)
	transaksiRepo := repository.NewTransaksiRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)

	// Services
	authSvc := services.NewAuthService(cfg, userRepo, tokenRepo)
	gudangSvc := services.NewGudangService(gudangRepo)
	barangSvc := services.NewBarangService(barangRepo, transaksiRepo)
	notifSvc := services.NewNotificationService(hub, notificationRepo, userRepo)
	transaksiSvc := services.NewTransaksiService(transaksiRepo, barangRepo, notifSvc)
	vehicleSvc := services.NewVehicleService(vehicleRepo)

	// Controllers
	authCtrl := controllers.NewAuthController(authSvc)
	gudangCtrl := controllers.NewGudangController(gudangSvc)
	barangCtrl := controllers.NewBarangController(barangSvc)
	transaksiCtrl := controllers.NewTransaksiController(transaksiSvc)
	notifCtrl := controllers.NewNotificationController(notificationRepo)
	vehicleCtrl := controllers.NewVehicleController(vehicleSvc)

	imagekitLib := lib.NewImageKit(cfg)
	uploadSvc := services.NewUploadService(imagekitLib)
	uploadCtrl := controllers.NewUploadController(uploadSvc)

	wsCtrl := controllers.NewWebSocketController(hub, cfg)

	app := fiber.New(fiber.Config{
		AppName:      "Warehouse API",
		ErrorHandler: errorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// CORS middleware — taruh sebelum routes
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,Ngrok-Skip-Browser-Warning",
		AllowCredentials: false,
	}))

	routes.NewRouter(app, cfg, authCtrl, gudangCtrl, barangCtrl, transaksiCtrl, uploadCtrl, wsCtrl, notifCtrl, vehicleCtrl).Setup()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	log.Printf("server starting on :%s\n", cfg.AppPort)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{"success": false, "error": err.Error()})
}
