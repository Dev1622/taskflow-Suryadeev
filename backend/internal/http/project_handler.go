package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"taskflow/backend/internal/models"
	"taskflow/backend/internal/service"
)

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	projects, err := s.projectService.List(r.Context(), user.UserID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	var req models.CreateProjectRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}
	project, err := s.projectService.Create(r.Context(), user.UserID, req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	project, err := s.projectService.Get(r.Context(), chi.URLParam(r, "id"), user.UserID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	var req models.UpdateProjectRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}
	project, err := s.projectService.Update(r.Context(), chi.URLParam(r, "id"), user.UserID, req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	user, _ := CurrentUser(r.Context())
	if err := s.projectService.Delete(r.Context(), chi.URLParam(r, "id"), user.UserID); err != nil {
		handleError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
