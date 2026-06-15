package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"speedtest/internal/config"
	"speedtest/internal/database"
	"speedtest/internal/handler"
	"speedtest/internal/middleware"
	"speedtest/internal/repository"
	"speedtest/internal/service"
	"speedtest/internal/static"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	redisRepo, err := repository.NewRedisRepository(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer redisRepo.Close()

	userRepo := repository.NewUserRepository(pool)
	testRepo := repository.NewTestRepository(pool)
	settingRepo := repository.NewSettingRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	networkRepo := repository.NewNetworkRepository(pool)
	geoDataRepo := repository.NewGeoDataRepository(pool)
	shareRepo := repository.NewShareRepository(pool)

	integrationSvc := service.NewIntegrationService(cfg, settingRepo, auditRepo)
	localesSvc := service.NewLocalesService(settingRepo, auditRepo)
	whatsappSvc := service.NewWhatsAppService(integrationSvc)
	emailSvc := service.NewEmailService(integrationSvc)

	authSvc := service.NewAuthService(cfg, userRepo, redisRepo, auditRepo, whatsappSvc, emailSvc, integrationSvc)
	if err := authSvc.EnsureAdmin(ctx); err != nil {
		log.Fatalf("ensure admin: %v", err)
	}

	geoipSvc := service.NewGeoIPService(cfg.GeoIPDBPath, networkRepo, geoDataRepo)
	if err := geoipSvc.ReloadNetworks(ctx); err != nil {
		log.Printf("warn: reload networks: %v", err)
	}
	defer geoipSvc.Close()

	userSvc := service.NewUserService(userRepo, auditRepo)
	speedSvc := service.NewSpeedTestService(testRepo)
	adminSvc := service.NewAdminService(userRepo, testRepo, settingRepo, auditRepo)
	networkSvc := service.NewNetworkService(networkRepo, geoDataRepo, geoipSvc, cfg.IconsDir, auditRepo)
	shareSvc := service.NewShareService(shareRepo, testRepo, settingRepo)

	handlers := handler.NewHandlers(authSvc, userSvc, speedSvc, adminSvc, integrationSvc, localesSvc, geoipSvc, networkSvc, shareSvc, cfg.IconsDir)
	authMw := middleware.AuthRequired(authSvc)
	optionalAuth := middleware.OptionalAuth(authSvc)

	app := fiber.New(fiber.Config{
		BodyLimit:    50 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-CSRF-Token",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowCredentials: true,
	}))
	app.Use(middleware.RateLimit(cfg, redisRepo))

	app.Get("/health", handler.Health)
	handlers.RegisterRoutes(app, authMw, optionalAuth)
	static.Register(app, cfg.StaticDir)

	go func() {
		addr := ":" + cfg.ServerPort
		log.Printf("server starting on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	_ = app.Shutdown()
}
