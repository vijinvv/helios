package main

import (
	"errors"
	"fmt"
	"helios/internal/platform/config"
	"helios/internal/platform/logger"
	"log/slog"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var migrationCfg config.Migration
	if err := config.Load(&migrationCfg); err != nil {
		logger.Default().Error("error loading config", "error", err)
		os.Exit(1)
	}

	log := logger.Default()

	switch migrationCfg.Database {
	case "postgres":
		migratePostgres(log, &migrationCfg)
	default:
		log.Error("unknown database", "database", migrationCfg.Database)
	}
}

func migratePostgres(logger *slog.Logger, migrationCfg *config.Migration) {
	m, err := migrate.New(fmt.Sprintf("file://%s", migrationCfg.MigrationDir), migrationCfg.DbURL)
	if err != nil {
		logger.Error("failed to create migrate instance", "error", err)
		os.Exit(1)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		logger.Error("migration failed", "error", err)
		os.Exit(1)
	}

	version, dirty, err := m.Version()
	if err != nil {
		logger.Error("failed to get migration version", "error", err)
		os.Exit(1)
	}

	logger.Info("migration completed successfully", "version", version, "dirty", dirty)
}
