package create

import (
	"log/slog"
	"net/http"

	"url-short/internal/storage"

	"github.com/go-chi/render"
)

type CreateProject interface {
	CreateProject(name string) (int, error)
}

type CreateProjectRequest struct {
	Name string `json:"name"`
}

func New(logger *slog.Logger, createProject CreateProject) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		var req CreateProjectRequest

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {

			logger.Error("Error decoding request",
				slog.Any("error", err),
			)

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{"error": "Invalid request format"})

			return
		}

		//TODO добавить валидацию имени проекта (не пустое, допустимые символы, длина и т.д.)

		projectID, err := createProject.CreateProject(req.Name)
		if err != nil {
			logger.Error("Storage error when creating project",
				slog.Any("error", err),
			)
			if err == storage.ErrExists {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, map[string]string{"error": "Project with this name already exists"})
				return
			}

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "Failed to create project"})
			return
		}

		logger.Info("Project created successfully",
			slog.Int("id", projectID),
			slog.String("name", req.Name),
		)

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, map[string]interface{}{
			"id":   projectID,
			"name": req.Name,
		})
	}
}
