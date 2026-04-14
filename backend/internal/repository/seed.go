package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func Seed(ctx context.Context, db *pgxpool.Pool) error {
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, "test@example.com").Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), 12)
	if err != nil {
		return err
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id
	`, "Test User", "test@example.com", string(hash)).Scan(&userID); err != nil {
		return err
	}

	var projectID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO projects (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, "TaskFlow Demo Project", "Seeded project for backend review", userID).Scan(&projectID); err != nil {
		return err
	}

	due1 := time.Now().UTC().AddDate(0, 0, 7)
	due2 := time.Now().UTC().AddDate(0, 0, 10)

	seedTasks := []struct {
		Title       string
		Description string
		Status      string
		Priority    string
		DueDate     *time.Time
	}{
		{Title: "Set up API routes", Description: "Wire up chi routes and middleware", Status: "todo", Priority: "high", DueDate: &due1},
		{Title: "Implement auth flow", Description: "Register and login with JWT", Status: "in_progress", Priority: "medium", DueDate: &due2},
		{Title: "Write Docker docs", Description: "Document local startup", Status: "done", Priority: "low", DueDate: nil},
	}

	for _, task := range seedTasks {
		_, err := tx.Exec(ctx, `
			INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
			VALUES ($1, $2, $3::task_status, $4::task_priority, $5, $6, $7, $8)
		`, task.Title, task.Description, task.Status, task.Priority, projectID, userID, userID, task.DueDate)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
