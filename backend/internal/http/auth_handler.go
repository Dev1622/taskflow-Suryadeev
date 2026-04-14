package http

import (
	"net/http"

	"taskflow/backend/internal/models"
	"taskflow/backend/internal/service"
)

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}

	response, err := s.authService.Register(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, response)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		handleError(w, service.ValidationError{Fields: map[string]string{"body": "must be valid JSON"}})
		return
	}

	response, err := s.authService.Login(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}
