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

	"construct/backend/internal/domain"
	"construct/backend/internal/feature/ahsp"
	"construct/backend/internal/feature/auth"
	"construct/backend/internal/feature/costestimate"
	"construct/backend/internal/feature/export"
	"construct/backend/internal/feature/group"
	"construct/backend/internal/feature/project"
	"construct/backend/internal/feature/projectplant"
	"construct/backend/internal/feature/projectsection"
	"construct/backend/internal/feature/rab"
	"construct/backend/internal/feature/schedule"
	"construct/backend/internal/feature/unitprice"
	"construct/backend/internal/feature/unitpricecategory"
	"construct/backend/internal/feature/user"
	"construct/backend/internal/feature/volume"
	"construct/backend/internal/feature/workspace"
	"construct/backend/internal/platform/config"
	"construct/backend/utils"
)

func New(db *gorm.DB, cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "construct",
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
		AllowHeaders:     []string{"Accept", "Content-Type", "X-CSRF-Token", "Authorization", utils.WorkspaceHeader},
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
	userRepo := user.NewRepository()
	userSvc := user.NewService(db, userRepo)
	userHandler := user.NewHandler(userSvc)
	authSvc := auth.NewService(db, userRepo, auth.NewRefreshTokenRepository(), cfg)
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
	volumeRepo := volume.NewRepository()
	volumeHandler := volume.NewHandler(volume.NewService(db, volumeRepo))
	rabHandler := rab.NewHandler(rab.NewService(db, rab.NewRepository(), volumeRepo))
	costEstimateHandler := costestimate.NewHandler(costestimate.NewService(db, costestimate.NewRepository()))
	exportHandler := export.NewHandler(export.NewService(db, export.NewRepository()))
	workspaceSvc := workspace.NewService(
		db,
		workspace.NewWorkspaceRepository(),
		userRepo,
	)
	workspaceHandler := workspace.NewHandler(workspaceSvc)

	// Auth & tenant context
	parseToken := func(token string) (*auth.SessionPayload, error) {
		return authSvc.ParseToken(auth.ParseTokenParams{Token: token})
	}
	authReq := utils.AuthMiddleware(parseToken)
	workspaceReq := utils.WorkspaceMiddleware(workspaceSvc.ResolveAccess)
	managerOnly := utils.RequireWorkspaceRole(domain.RoleManager)
	adminOnly := utils.RequireRole(domain.RoleAdmin)

	// Feature-owned routes
	authHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	groupHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	sectionHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	plantHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	projectHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	scheduleHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	unitPriceHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	unitPriceCategoryHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	ahspHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	volumeHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	rabHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	costEstimateHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	exportHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	workspaceHandler.RegisterRoutes(api, authReq, managerOnly, workspaceReq)
	userHandler.RegisterRoutes(api, authReq, adminOnly)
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
