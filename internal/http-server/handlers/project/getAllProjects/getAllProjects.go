package getAllProjects

import (
	"log/slog"
	"net/http"
	"url-short/internal/storage/sqlite"

	"github.com/go-chi/render"
)

type GetAllProjects interface {
	GetAllProjects() ([]sqlite.Project, error)
}

func New(logger *slog.Logger, getAllProjects GetAllProjects) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		projects, err := getAllProjects.GetAllProjects()
		if err != nil {
			logger.Error("Storage error when fetching all projects",
				slog.Any("error", err),
			)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to fetch projects"})
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, projects)
	}
}
