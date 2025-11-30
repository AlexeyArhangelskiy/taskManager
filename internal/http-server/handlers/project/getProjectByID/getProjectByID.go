package getProjectByID

import (
	"log/slog"
	"net/http"
	"strconv"
	"url-short/internal/storage/sqlite"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type GetProjectByID interface {
	GetProjectByID(id int) (*sqlite.Project, error)
}

func New(logger *slog.Logger, getProjectByID GetProjectByID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		idParam := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			logger.Error("Invalid project ID parameter",
				slog.String("id", idParam),
				slog.Any("error", err),
			)
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid project ID"})
			return
		}

		project, err := getProjectByID.GetProjectByID(id)
		if err != nil {
			logger.Error("Storage error when fetching project by ID",
				slog.Int("id", id),
				slog.Any("error", err),
			)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to fetch project"})
			return
		}

		if project == nil {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Project not found"})
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, project)
	}
}
