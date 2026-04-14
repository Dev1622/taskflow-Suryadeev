package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"taskflow/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

type TaskRecord struct {
	Task      models.Task
	ProjectID string
	OwnerID   string
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) ListByProject(ctx context.Context, projectID string, filters models.TaskFilters) ([]models.Task, error) {
	query := `
		SELECT id, title, COALESCE(description, ''), status::text, priority::text, project_id, assignee_id, creator_id,
			CASE WHEN due_date IS NULL THEN NULL ELSE to_char(due_date, 'YYYY-MM-DD') END AS due_date,
			created_at, updated_at
		FROM tasks
		WHERE project_id = $1
	`
	args := []any{projectID}
	argPos := 2

	if filters.Status != "" {
		query += fmt.Sprintf(" AND status = $%d::task_status", argPos)
		args = append(args, filters.Status)
		argPos++
	}
	if filters.AssigneeID != "" {
		query += fmt.Sprintf(" AND assignee_id = $%d", argPos)
		args = append(args, filters.AssigneeID)
		argPos++
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r *TaskRepository) Create(ctx context.Context, projectID, creatorID, title, description, priority string, assigneeID *string, dueDate *time.Time) (models.Task, error) {
	var task models.Task
	var dueDateValue any
	if dueDate != nil {
		dueDateValue = *dueDate
	}

	err := r.db.QueryRow(ctx, `
		INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		VALUES ($1, $2, 'todo', $3::task_priority, $4, $5, $6, $7)
		RETURNING id, title, COALESCE(description, ''), status::text, priority::text, project_id, assignee_id, creator_id,
			CASE WHEN due_date IS NULL THEN NULL ELSE to_char(due_date, 'YYYY-MM-DD') END AS due_date,
			created_at, updated_at
	`, title, nullableString(description), priority, projectID, assigneeID, creatorID, dueDateValue).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
	)
	return task, err
}

func (r *TaskRepository) GetByID(ctx context.Context, taskID string) (TaskRecord, error) {
	var record TaskRecord
	var task models.Task
	err := r.db.QueryRow(ctx, `
		SELECT t.id, t.title, COALESCE(t.description, ''), t.status::text, t.priority::text, t.project_id, t.assignee_id, t.creator_id,
			CASE WHEN t.due_date IS NULL THEN NULL ELSE to_char(t.due_date, 'YYYY-MM-DD') END AS due_date,
			t.created_at, t.updated_at, p.owner_id
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		WHERE t.id = $1
	`).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt, &record.OwnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TaskRecord{}, pgx.ErrNoRows
	}
	record.Task = task
	record.ProjectID = task.ProjectID
	return record, err
}

func (r *TaskRepository) Update(ctx context.Context, taskID string, req models.UpdateTaskRequest, dueDate *time.Time, clearDueDate bool) (models.Task, error) {
	assigneeArg := "__KEEP__"
	if req.AssigneeID != nil {
		assigneeArg = strings.TrimSpace(*req.AssigneeID)
	}

	dueDateArg := "__KEEP__"
	if clearDueDate {
		dueDateArg = ""
	} else if dueDate != nil {
		dueDateArg = dueDate.Format("2006-01-02")
	}

	var task models.Task
	err := r.db.QueryRow(ctx, `
		UPDATE tasks
		SET title = COALESCE($2, title),
			description = CASE WHEN $3 IS NULL THEN description ELSE $3 END,
			status = COALESCE($4::task_status, status),
			priority = COALESCE($5::task_priority, priority),
			assignee_id = CASE WHEN $6::text = '__KEEP__' THEN assignee_id ELSE NULLIF($6::text, '')::uuid END,
			due_date = CASE WHEN $7::text = '__KEEP__' THEN due_date ELSE NULLIF($7::text, '')::date END,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, title, COALESCE(description, ''), status::text, priority::text, project_id, assignee_id, creator_id,
			CASE WHEN due_date IS NULL THEN NULL ELSE to_char(due_date, 'YYYY-MM-DD') END AS due_date,
			created_at, updated_at
	`, taskID, req.Title, nullableStringPointer(req.Description), req.Status, req.Priority, assigneeArg, dueDateArg).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Task{}, pgx.ErrNoRows
	}
	return task, err
}

func (r *TaskRepository) Delete(ctx context.Context, taskID string) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, taskID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func scanTask(row interface{ Scan(...any) error }) (models.Task, error) {
	var task models.Task
	err := row.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)
	return task, err
}

func nullableStringPointer(value *string) any {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return trimmed
}
