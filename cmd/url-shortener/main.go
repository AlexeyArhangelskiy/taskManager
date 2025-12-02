package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"url-short/internal/config"
	createProject "url-short/internal/http-server/handlers/project/create"
	deleteProject "url-short/internal/http-server/handlers/project/deleteProject"
	getAllProjects "url-short/internal/http-server/handlers/project/getAllProjects"
	getProjectByID "url-short/internal/http-server/handlers/project/getProjectByID"
	completeTask "url-short/internal/http-server/handlers/tasks/completeTask"
	createTask "url-short/internal/http-server/handlers/tasks/createTask"
	deleteTask "url-short/internal/http-server/handlers/tasks/deleteTask"
	getTask "url-short/internal/http-server/handlers/tasks/getTask"
	"url-short/internal/storage/sqlite"

	"github.com/go-chi/chi/v5"
)

const (
	envLocal = "local"
	envProd  = "production"
	envDev   = "development"
)

func main() {
	// TODO: init config
	cfg := config.MustLoadConfig()

	fmt.Printf("Loaded config: %+v\n", cfg)

	// TODO: init logger
	log := setupLogger(cfg.Env)
	log.Info("Starting application", slog.String("env", cfg.Env))
	log.Debug("Debugging is enabled")

	// TODO: init database
	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("Failed to initialize storage", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("Storage initialized successfully", slog.String("storage_path", cfg.StoragePath))

	// TODO: init router
	router := chi.NewRouter()

	router.Route("/project", func(r chi.Router) {
		r.Post("/", createProject.New(log, storage))
		r.Get("/", getAllProjects.New(log, storage))
		r.Get("/{id}", getProjectByID.New(log, storage))
		r.Delete("/{id}", deleteProject.New(log, storage))
	})

	router.Route("/task", func(r chi.Router) {
		r.Post("/", createTask.New(log, storage))
		r.Get("/", getTask.New(log, storage))
		r.Post("/", completeTask.New(log, storage))
		r.Delete("/{id}", deleteTask.New(log, storage))
	})

	// TODO: start server
	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	log.Info("Starting server", slog.String("address", cfg.HTTPServer.Address))
	if err := srv.ListenAndServe(); err != nil {
		log.Error("Failed to start server", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	case envDev:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	}
	return log
}
