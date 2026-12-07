// Command seed populates development seed data into the database.
package main

import (
	"log/slog"
	"os"

	"construct/backend/internal/platform/config"
	"construct/backend/internal/platform/database"
	"construct/backend/internal/platform/database/seeder"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		slog.Error("open database", "err", err)
		os.Exit(1)
	}

	if err := seeder.Seed(seeder.SeedParams{
		DB:            db,
		IsDev:         cfg.IsDev(),
		AdminEmail:    cfg.SeedAdminEmail,
		AdminPassword: cfg.SeedAdminPassword,
	}); err != nil {
		slog.Error("seed database", "err", err)
		os.Exit(1)
	}

	slog.Info("database seeded successfully")
}
