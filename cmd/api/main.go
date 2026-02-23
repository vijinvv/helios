package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"helios/internal/job"
	"helios/internal/platform/config"
	"helios/internal/platform/logger"
	"helios/internal/platform/middleware"
	"helios/internal/storage/postgres"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	var apiConfig config.ApiConfig
	if err := config.Load(&apiConfig); err != nil {
		logger.Default().Error("error loading config", "error", err)
		os.Exit(1)
	}

	log := logger.New(apiConfig.Env)

	if err := run(log, &apiConfig); err != nil {
		log.With("error", err).Error("application error")
		os.Exit(1)
	}
}

func run(log *slog.Logger, apiConfig *config.ApiConfig) error {
	db, err := postgres.Connect(&apiConfig.PGConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}

	r := registerRoutes(log, db)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", apiConfig.Server.Port),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("starting server", "port", apiConfig.Server.Port)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.With("error", err).Error("server error")
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	shutDownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Info("shutdown signal received")

	if err := server.Shutdown(shutDownCtx); err != nil {
		log.With("error", err).Error("server shutdown error")
	}

	log.Info("graceful shutdown completed")

	return nil
}

func registerRoutes(logger *slog.Logger, db *sql.DB) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.AccessLog)

	jobRepo := postgres.NewJobRepository(db)
	jobService := job.NewService(jobRepo)
	jobHandler := job.NewHandler(jobService)

	r.Mount("/jobs", job.Routes(jobHandler))

	return r
}
