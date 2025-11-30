package deleteProject

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type DeleteProject interface {
	DeleteProject(id int) error
}

func New(logger *slog.Logger, deleteProject DeleteProject) http.HandlerFunc {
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

		err = deleteProject.DeleteProject(id)
		if err != nil {
			logger.Error("Storage error when deleting project",
				slog.Int("id", id),
				slog.Any("error", err),
			)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to delete project"})
			return
		}

		render.Status(r, http.StatusNoContent)
	}
}
