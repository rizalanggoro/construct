package server

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/ahsp"
	"musashi/backend/internal/feature/auth"
	"musashi/backend/internal/feature/boq"
	"musashi/backend/internal/feature/costestimate"
	"musashi/backend/internal/feature/export"
	"musashi/backend/internal/feature/group"
	"musashi/backend/internal/feature/project"
	"musashi/backend/internal/feature/projectplant"
	"musashi/backend/internal/feature/projectsection"
	"musashi/backend/internal/feature/rab"
	"musashi/backend/internal/feature/schedule"
	"musashi/backend/internal/feature/unitprice"
	"musashi/backend/internal/feature/unitpricecategory"
	"musashi/backend/internal/feature/volume"
	"musashi/backend/internal/platform/config"
	"musashi/backend/utils"
)

func New(db *gorm.DB, cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "musashi",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	})

	app.Use(requestid.New(), recover.New(), logger.New())

	var allowedOrigins []string
	for _, o := range strings.Split(cfg.AllowedOrigins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			allowedOrigins = append(allowedOrigins, o)
		}
	}
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"http://localhost:5173"}
	}

	corsCfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Content-Type", "X-CSRF-Token", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}
	if cfg.AllowedOrigins == "*" {
		corsCfg.AllowOriginsFunc = func(origin string) bool {
			return true
		}
	} else {
		corsCfg.AllowOrigins = allowedOrigins
	}
	app.Use(cors.New(corsCfg))

	// Root health check
	app.Get("/health", health(db))

	api := app.Group("/api/v1")

	// System & Health
	api.Get("/health", health(db))

	// Feature handlers (Repository -> Service -> Handler)
	authSvc := auth.NewService(db, auth.NewUserRepository(), auth.NewRefreshTokenRepository(), cfg)
	authHandler := auth.NewHandler(authSvc)
	groupHandler := group.NewHandler(group.NewService(db, group.NewRepository()))
	sectionRepo := projectsection.NewRepository()
	plantRepo := projectplant.NewRepository()
	projectHandler := project.NewHandler(project.NewService(db, project.NewRepository(), sectionRepo, plantRepo))
	sectionHandler := projectsection.NewHandler(projectsection.NewService(db, sectionRepo))
	plantHandler := projectplant.NewHandler(projectplant.NewService(db, plantRepo))
	scheduleHandler := schedule.NewHandler(schedule.NewService(db, schedule.NewRepository()))
	unitPriceCategoryRepo := unitpricecategory.NewRepository()
	unitPriceHandler := unitprice.NewHandler(unitprice.NewService(db, unitprice.NewRepository(), unitPriceCategoryRepo))
	unitPriceCategoryHandler := unitpricecategory.NewHandler(unitpricecategory.NewService(db, unitPriceCategoryRepo))
	ahspHandler := ahsp.NewHandler(ahsp.NewService(db, ahsp.NewRepository()))
	boqHandler := boq.NewHandler(boq.NewService(db, boq.NewRepository()))
	volumeHandler := volume.NewHandler(volume.NewService(db, volume.NewRepository(), boq.NewItemRepository()))
	rabHandler := rab.NewHandler(rab.NewService(db, rab.NewRepository(), boq.NewItemRepository()))
	costEstimateHandler := costestimate.NewHandler(costestimate.NewService(db, costestimate.NewRepository()))
	exportHandler := export.NewHandler(export.NewService(db, export.NewRepository()))

	// Auth
	parseToken := func(token string) (*auth.SessionPayload, error) {
		return authSvc.ParseToken(auth.ParseTokenParams{Token: token})
	}
	api.Post("/auth/login", authHandler.Login)
	api.Post("/auth/refresh", authHandler.Refresh)
	api.Post("/auth/logout", authHandler.Logout)

	// Protected routes
	authReq := utils.AuthMiddleware(parseToken)
	adminOnly := utils.RequireRole(domain.RoleAdmin)

	// Groups
	api.Get("/groups", authReq, groupHandler.List)
	api.Post("/groups", authReq, adminOnly, groupHandler.Create)
	api.Put("/groups/:id", authReq, adminOnly, groupHandler.Update)
	api.Delete("/groups/:id", authReq, adminOnly, groupHandler.Delete)

	// Project Sections
	api.Get("/project-sections", authReq, sectionHandler.List)
	api.Post("/project-sections", authReq, adminOnly, sectionHandler.Create)
	api.Put("/project-sections/:id", authReq, adminOnly, sectionHandler.Update)
	api.Delete("/project-sections/:id", authReq, adminOnly, sectionHandler.Delete)

	// Project Plants
	api.Get("/project-plants", authReq, plantHandler.List)
	api.Post("/project-plants", authReq, adminOnly, plantHandler.Create)
	api.Put("/project-plants/:id", authReq, adminOnly, plantHandler.Update)
	api.Delete("/project-plants/:id", authReq, adminOnly, plantHandler.Delete)

	// Projects
	api.Get("/projects", authReq, projectHandler.List)
	api.Post("/projects", authReq, adminOnly, projectHandler.Create)
	api.Get("/projects/:id", authReq, projectHandler.Get)
	api.Put("/projects/:id", authReq, adminOnly, projectHandler.Update)
	api.Delete("/projects/:id", authReq, adminOnly, projectHandler.Delete)

	// Schedules
	api.Get("/projects/:id/schedules", authReq, scheduleHandler.ListByProject)
	api.Post("/projects/:id/schedules", authReq, adminOnly, scheduleHandler.Create)
	api.Put("/schedules/:id", authReq, adminOnly, scheduleHandler.Update)
	api.Delete("/schedules/:id", authReq, adminOnly, scheduleHandler.Delete)

	// Unit Prices
	api.Get("/unit-prices", authReq, unitPriceHandler.List)
	api.Post("/unit-prices", authReq, adminOnly, unitPriceHandler.Create)
	api.Put("/unit-prices/:id", authReq, adminOnly, unitPriceHandler.Update)
	api.Delete("/unit-prices/:id", authReq, adminOnly, unitPriceHandler.Delete)

	// Unit Price Categories
	api.Get("/unit-price-categories", authReq, unitPriceCategoryHandler.List)
	api.Post("/unit-price-categories", authReq, adminOnly, unitPriceCategoryHandler.Create)
	api.Put("/unit-price-categories/:id", authReq, adminOnly, unitPriceCategoryHandler.Update)
	api.Delete("/unit-price-categories/:id", authReq, adminOnly, unitPriceCategoryHandler.Delete)

	// AHSP
	api.Get("/ahsps", authReq, ahspHandler.List)
	api.Post("/ahsps", authReq, adminOnly, ahspHandler.Create)
	api.Get("/ahsps/:id", authReq, ahspHandler.Get)
	api.Put("/ahsps/:id", authReq, adminOnly, ahspHandler.Update)
	api.Delete("/ahsps/:id", authReq, adminOnly, ahspHandler.Delete)

	// BOQ
	api.Get("/boq", authReq, boqHandler.ListSummary)
	api.Get("/projects/:id/boq", authReq, boqHandler.GetProjectBoq)

	// Volume (take-off)
	api.Get("/projects/:id/volumes", authReq, volumeHandler.List)
	api.Post("/projects/:id/volumes", authReq, volumeHandler.Create)
	api.Put("/volumes/:id", authReq, volumeHandler.Update)
	api.Delete("/volumes/:id", authReq, adminOnly, volumeHandler.Delete)

	// RAB
	api.Get("/projects/:id/rab", authReq, rabHandler.GetProjectRab)
	api.Post("/projects/:id/rab", authReq, adminOnly, rabHandler.Create)
	api.Put("/rab-items/:id", authReq, adminOnly, rabHandler.Update)
	api.Delete("/rab-items/:id", authReq, adminOnly, rabHandler.Delete)

	// Cost Estimate
	api.Get("/projects/:id/cost-estimate", authReq, costEstimateHandler.GetSummary)

	// Exports
	api.Get("/projects/:id/exports/volume.xlsx", authReq, exportHandler.VolumeExcel)
	api.Get("/projects/:id/exports/rab.xlsx", authReq, exportHandler.RabExcel)
	api.Get("/projects/:id/exports/rab.pdf", authReq, exportHandler.RabPdf)

	return app
}

type HealthResponse struct {
	Status   string `json:"status" validate:"required" example:"ok"`
	Database string `json:"database" validate:"required" example:"up"`
	Time     string `json:"time,omitempty" example:"2026-10-29T12:00:00Z"`
}

// health godoc
// @id          getHealth
// @Summary     Service health
// @Description Service and database are reachable
// @Tags        system
// @Produce     json
// @Success     200 {object} HealthResponse
// @Failure     503 {object} HealthResponse
// @Router      /health [get]
func health(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		if db == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "degraded",
				"database": "down",
			})
		}
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(c.Context()) != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "degraded",
				"database": "down",
			})
		}

		return c.JSON(fiber.Map{
			"status":   "ok",
			"database": "up",
			"time":     time.Now().UTC().Format(time.RFC3339),
		})
	}
}
