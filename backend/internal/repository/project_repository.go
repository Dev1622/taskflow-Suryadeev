package repository

import (
	"context"
	"errors"

	"taskflow/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) ListAccessible(ctx context.Context, userID string) ([]models.Project, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT p.id, p.name, COALESCE(p.description, ''), p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id AND t.assignee_id = $1
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var project models.Project
		if err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (r *ProjectRepository) Create(ctx context.Context, ownerID, name, description string) (models.Project, error) {
	var project models.Project
	if err := r.db.QueryRow(ctx, `
		INSERT INTO projects (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, COALESCE(description, ''), owner_id, created_at
	`, name, nullableString(description), ownerID).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt); err != nil {
		return models.Project{}, err
	}
	return project, nil
}

func (r *ProjectRepository) GetAccessibleByID(ctx context.Context, projectID, userID string) (models.Project, error) {
	var project models.Project
	err := r.db.QueryRow(ctx, `
		SELECT p.id, p.name, COALESCE(p.description, ''), p.owner_id, p.created_at
		FROM projects p
		WHERE p.id = $1
		AND (
			p.owner_id = $2
			OR EXISTS (
				SELECT 1 FROM tasks t
				WHERE t.project_id = p.id AND t.assignee_id = $2
			)
		)
	`, projectID, userID).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Project{}, pgx.ErrNoRows
	}
	return project, err
}

func (r *ProjectRepository) GetByID(ctx context.Context, projectID string) (models.Project, error) {
	var project models.Project
	err := r.db.QueryRow(ctx, `
		SELECT id, name, COALESCE(description, ''), owner_id, created_at
		FROM projects
		WHERE id = $1
	`, projectID).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Project{}, pgx.ErrNoRows
	}
	return project, err
}

func (r *ProjectRepository) Update(ctx context.Context, projectID string, name, description *string) (models.Project, error) {
	var project models.Project
	err := r.db.QueryRow(ctx, `
		UPDATE projects
		SET name = COALESCE($2, name),
			description = CASE WHEN $3 IS NULL THEN description ELSE $3 END
		WHERE id = $1
		RETURNING id, name, COALESCE(description, ''), owner_id, created_at
	`, projectID, name, description).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Project{}, pgx.ErrNoRows
	}
	return project, err
}

func (r *ProjectRepository) Delete(ctx context.Context, projectID string) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
