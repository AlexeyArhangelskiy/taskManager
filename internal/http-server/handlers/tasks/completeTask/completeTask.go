package completetask

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/render"
)

type CompleteTask interface {
	CompleteTask(taskID int) error
}

type CompleteTaskRequest struct {
	TaskID int `json:"task_id"`
}

func New(logger *slog.Logger, completeTask CompleteTask) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		var req CompleteTaskRequest

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			logger.Error("Error decoding request",
				slog.Any("error", err),
			)

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid request format"})

			return
		}

		if req.TaskID <= 0 {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "TaskID must be > 0"})
			return
		}

		err = completeTask.CompleteTask(req.TaskID)
		if err != nil {
			logger.Error("Storage error when completing task",
				slog.Any("error", err),
			)

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to complete task"})
			return
		}

		logger.Info("Task completed successfully",
			slog.Int("task_id", req.TaskID),
		)

		render.Status(r, http.StatusOK)
		render.JSON(w, r, map[string]interface{}{
			"task_id": req.TaskID,
			"status":  "completed",
		})
	}
}
