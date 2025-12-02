package deleteTask

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type DeleteTask interface {
	DeleteTask(id int) error
}

func New(logger *slog.Logger, deleteTask DeleteTask) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		idParam := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			logger.Error("Invalid task ID parameter",
				slog.String("id", idParam),
				slog.Any("error", err),
			)
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid task ID"})
			return
		}

		err = deleteTask.DeleteTask(id)
		if err != nil {
			logger.Error("Storage error when deleting task",
				slog.Int("id", id),
				slog.Any("error", err),
			)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to delete task"})
			return
		}

		render.Status(r, http.StatusNoContent)
	}
}
