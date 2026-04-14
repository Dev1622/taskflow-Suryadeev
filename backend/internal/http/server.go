package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	appauth "taskflow/backend/internal/auth"
	"taskflow/backend/internal/service"
)

type Dependencies struct {
	Logger         *slog.Logger
	TokenManager   *appauth.TokenManager
	AuthService    *service.AuthService
	ProjectService *service.ProjectService
	TaskService    *service.TaskService
}

type Server struct {
	logger         *slog.Logger
	tokens         *appauth.TokenManager
	authService    *service.AuthService
	projectService *service.ProjectService
	taskService    *service.TaskService
}

func NewServer(deps Dependencies) *Server {
	return &Server{
		logger:         deps.Logger,
		tokens:         deps.TokenManager,
		authService:    deps.AuthService,
		projectService: deps.ProjectService,
		taskService:    deps.TaskService,
	}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(loggingMiddleware(s.logger))
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", s.handleRegister)
		r.Post("/login", s.handleLogin)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware(s.tokens))
		r.Get("/projects", s.handleListProjects)
		r.Post("/projects", s.handleCreateProject)
		r.Get("/projects/{id}", s.handleGetProject)
		r.Patch("/projects/{id}", s.handleUpdateProject)
		r.Delete("/projects/{id}", s.handleDeleteProject)
		r.Get("/projects/{id}/tasks", s.handleListTasks)
		r.Post("/projects/{id}/tasks", s.handleCreateTask)
		r.Patch("/tasks/{id}", s.handleUpdateTask)
		r.Delete("/tasks/{id}", s.handleDeleteTask)
	})

	return r
}
