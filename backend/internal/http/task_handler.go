package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"taskflow/backend/internal/models"
	"taskflow/backend/internal/service"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	filters := models.TaskFilters{
		Status:     r.URL.Query().Get("status"),
		AssigneeID: r.URL.Query().Get("assignee"),
	}
	tasks, err := s.taskService.List(r.Context(), chi.URLParam(r, "id"), user.UserID, filters)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	var req models.CreateTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}
	task, err := s.taskService.Create(r.Context(), chi.URLParam(r, "id"), user.UserID, req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	var req models.UpdateTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}
	task, err := s.taskService.Update(r.Context(), chi.URLParam(r, "id"), user.UserID, req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	if err := s.taskService.Delete(r.Context(), chi.URLParam(r, "id"), user.UserID); err != nil {
		handleError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
