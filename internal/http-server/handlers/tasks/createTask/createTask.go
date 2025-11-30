package createtask

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/render"
)

type CreateTask interface {
	CreateTask(projectID int, title string) (int, error)
}

type CreateTaskRequest struct {
	ProjectID int    `json:"project_id"`
	Title     string `json:"title"`
}

func New(logger *slog.Logger, createTask CreateTask) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		var req CreateTaskRequest

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			logger.Error("Error decoding request",
				slog.Any("error", err),
			)

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid request format"})

			return
		}

		// Простая валидация входящих данных
		if req.ProjectID <= 0 || req.Title == "" {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "ProjectID must be > 0 and title must not be empty"})
			return
		}

		taskID, err := createTask.CreateTask(req.ProjectID, req.Title)
		if err != nil {
			logger.Error("Storage error when creating task",
				slog.Any("error", err),
			)

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to create task"})
			return
		}

		logger.Info("Task created successfully",
			slog.Int("id", taskID),
			slog.Int("project_id", req.ProjectID),
			slog.String("title", req.Title),
		)

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, map[string]interface{}{
			"id":         taskID,
			"project_id": req.ProjectID,
			"title":      req.Title,
		})
	}
}
