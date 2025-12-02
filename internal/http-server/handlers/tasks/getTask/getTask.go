package gettask

import (
	"log/slog"
	"net/http"
	"strconv"

	"url-short/internal/storage/sqlite"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type GetTask interface {
	GetTask(taskID int) (*sqlite.Task, error)
}

type Task struct {
	ID        int    `json:"id"`
	ProjectID int    `json:"project_id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func New(logger *slog.Logger, getTask GetTask) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		taskIDStr := chi.URLParam(r, "taskID")
		taskID, err := strconv.Atoi(taskIDStr)
		if err != nil {
			logger.Error("Invalid task ID",
				slog.String("taskID", taskIDStr),
				slog.Any("error", err),
			)

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid task ID"})
			return
		}

		task, err := getTask.GetTask(taskID)
		if err != nil {
			logger.Error("Storage error when getting task",
				slog.Int("taskID", taskID),
				slog.Any("error", err),
			)

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to get task"})
			return
		}

		if task == nil {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Task not found"})
			return
		}

		logger.Info("Task retrieved successfully",
			slog.Int("id", task.ID),
			slog.Int("project_id", task.ProjectID),
			slog.String("title", task.Title),
			slog.Bool("completed", task.Completed),
		)

		render.Status(r, http.StatusOK)
		render.JSON(w, r, task)
	}
}
