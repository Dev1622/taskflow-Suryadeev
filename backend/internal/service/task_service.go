package service

import (
	"context"
	"strings"
	"time"

	"taskflow/backend/internal/models"
	"taskflow/backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type TaskService struct {
	tasks    *repository.TaskRepository
	projects *repository.ProjectRepository
	users    *repository.UserRepository
}

func NewTaskService(tasks *repository.TaskRepository, projects *repository.ProjectRepository, users *repository.UserRepository) *TaskService {
	return &TaskService{tasks: tasks, projects: projects, users: users}
}

func (s *TaskService) List(ctx context.Context, projectID, userID string, filters models.TaskFilters) ([]models.Task, error) {
	if _, err := s.projects.GetAccessibleByID(ctx, projectID, userID); err != nil {
		if err == pgx.ErrNoRows {
			return nil, NotFoundError{}
		}
		return nil, err
	}
	if filters.Status != "" && !isValidStatus(filters.Status) {
		return nil, ValidationError{Fields: map[string]string{"status": "must be one of todo, in_progress, done"}}
	}
	if filters.AssigneeID != "" {
		exists, err := s.users.ExistsByID(ctx, filters.AssigneeID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ValidationError{Fields: map[string]string{"assignee": "not found"}}
		}
	}
	return s.tasks.ListByProject(ctx, projectID, filters)
}

func (s *TaskService) Create(ctx context.Context, projectID, userID string, req models.CreateTaskRequest) (models.Task, error) {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Task{}, NotFoundError{}
		}
		return models.Task{}, err
	}
	if project.OwnerID != userID {
		return models.Task{}, ForbiddenError{}
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "is required"
	}
	if !isValidPriority(req.Priority) {
		fields["priority"] = "must be one of low, medium, high"
	}

	assigneeID := normalizeOptionalID(req.AssigneeID)
	if assigneeID != nil && *assigneeID != "" {
		exists, err := s.users.ExistsByID(ctx, *assigneeID)
		if err != nil {
			return models.Task{}, err
		}
		if !exists {
			fields["assignee_id"] = "not found"
		}
	}

	dueDate, dueDateErr := parseOptionalDate(req.DueDate)
	if dueDateErr != "" {
		fields["due_date"] = dueDateErr
	}
	if len(fields) > 0 {
		return models.Task{}, ValidationError{Fields: fields}
	}

	if assigneeID != nil && *assigneeID == "" {
		assigneeID = nil
	}
	return s.tasks.Create(ctx, projectID, userID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), req.Priority, assigneeID, dueDate)
}

func (s *TaskService) Update(ctx context.Context, taskID, userID string, req models.UpdateTaskRequest) (models.Task, error) {
	record, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Task{}, NotFoundError{}
		}
		return models.Task{}, err
	}
	if record.OwnerID != userID && record.Task.CreatorID != userID {
		return models.Task{}, ForbiddenError{}
	}

	fields := map[string]string{}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		fields["title"] = "cannot be empty"
	}
	if req.Status != nil && !isValidStatus(*req.Status) {
		fields["status"] = "must be one of todo, in_progress, done"
	}
	if req.Priority != nil && !isValidPriority(*req.Priority) {
		fields["priority"] = "must be one of low, medium, high"
	}

	assigneeID := normalizeOptionalID(req.AssigneeID)
	if req.AssigneeID != nil && assigneeID != nil && *assigneeID != "" {
		exists, err := s.users.ExistsByID(ctx, *assigneeID)
		if err != nil {
			return models.Task{}, err
		}
		if !exists {
			fields["assignee_id"] = "not found"
		}
	}

	dueDate, dueDateErr := parseOptionalDate(req.DueDate)
	if dueDateErr != "" {
		fields["due_date"] = dueDateErr
	}
	if len(fields) > 0 {
		return models.Task{}, ValidationError{Fields: fields}
	}

	cleanReq := req
	cleanReq.Title = trimOptional(req.Title)
	cleanReq.Description = trimOptional(req.Description)
	cleanReq.AssigneeID = assigneeID
	clearDueDate := req.DueDate != nil && strings.TrimSpace(*req.DueDate) == ""

	return s.tasks.Update(ctx, taskID, cleanReq, dueDate, clearDueDate)
}

func (s *TaskService) Delete(ctx context.Context, taskID, userID string) error {
	record, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return NotFoundError{}
		}
		return err
	}
	if record.OwnerID != userID && record.Task.CreatorID != userID {
		return ForbiddenError{}
	}
	return s.tasks.Delete(ctx, taskID)
}

func isValidStatus(status string) bool {
	switch status {
	case "todo", "in_progress", "done":
		return true
	default:
		return false
	}
}

func isValidPriority(priority string) bool {
	switch priority {
	case "low", "medium", "high":
		return true
	default:
		return false
	}
}

func normalizeOptionalID(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func parseOptionalDate(value *string) (*time.Time, string) {
	if value == nil {
		return nil, ""
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, ""
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, "must be in YYYY-MM-DD format"
	}
	return &parsed, ""
}
