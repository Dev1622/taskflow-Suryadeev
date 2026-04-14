package service

import (
	"context"
	"strings"

	"taskflow/backend/internal/models"
	"taskflow/backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type ProjectService struct {
	projects *repository.ProjectRepository
	tasks    *repository.TaskRepository
	users    *repository.UserRepository
}

func NewProjectService(projects *repository.ProjectRepository, tasks *repository.TaskRepository, users *repository.UserRepository) *ProjectService {
	return &ProjectService{projects: projects, tasks: tasks, users: users}
}

func (s *ProjectService) List(ctx context.Context, userID string) ([]models.Project, error) {
	return s.projects.ListAccessible(ctx, userID)
}

func (s *ProjectService) Create(ctx context.Context, userID string, req models.CreateProjectRequest) (models.Project, error) {
	if strings.TrimSpace(req.Name) == "" {
		return models.Project{}, ValidationError{Fields: map[string]string{"name": "is required"}}
	}
	return s.projects.Create(ctx, userID, strings.TrimSpace(req.Name), strings.TrimSpace(req.Description))
}

func (s *ProjectService) Get(ctx context.Context, projectID, userID string) (models.Project, error) {
	project, err := s.projects.GetAccessibleByID(ctx, projectID, userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Project{}, NotFoundError{}
		}
		return models.Project{}, err
	}

	tasks, err := s.tasks.ListByProject(ctx, projectID, models.TaskFilters{})
	if err != nil {
		return models.Project{}, err
	}
	project.Tasks = tasks
	return project, nil
}

func (s *ProjectService) Update(ctx context.Context, projectID, userID string, req models.UpdateProjectRequest) (models.Project, error) {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Project{}, NotFoundError{}
		}
		return models.Project{}, err
	}
	if project.OwnerID != userID {
		return models.Project{}, ForbiddenError{}
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return models.Project{}, ValidationError{Fields: map[string]string{"name": "cannot be empty"}}
	}
	return s.projects.Update(ctx, projectID, trimOptional(req.Name), req.Description)
}

func (s *ProjectService) Delete(ctx context.Context, projectID, userID string) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return NotFoundError{}
		}
		return err
	}
	if project.OwnerID != userID {
		return ForbiddenError{}
	}
	return s.projects.Delete(ctx, projectID)
}

func (s *ProjectService) EnsureVisible(ctx context.Context, projectID, userID string) (models.Project, error) {
	project, err := s.projects.GetAccessibleByID(ctx, projectID, userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Project{}, NotFoundError{}
		}
		return models.Project{}, err
	}
	return project, nil
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
