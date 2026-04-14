package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	appauth "taskflow/backend/internal/auth"
	apphttp "taskflow/backend/internal/http"
	"taskflow/backend/internal/models"
	"taskflow/backend/internal/repository"
	"taskflow/backend/internal/service"
)

type testApp struct {
	server *httptest.Server
	dbURL  string
}

func TestRegisterSuccess(t *testing.T) {
	app := setupTestApp(t)


	payload := map[string]string{
		"name":     "Jane Doe",
		"email":    "jane@example.com",
		"password": "secret123",
	}

	res := app.doJSON(t, http.MethodPost, "/auth/register", payload, "")
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 201, got %d: %s", res.StatusCode, string(body))
	}

	var auth models.AuthResponse
	decodeBody(t, res.Body, &auth)
	if auth.User.Email != "jane@example.com" {
		t.Fatalf("expected registered email, got %s", auth.User.Email)
	}
	if auth.Token == "" {
		t.Fatal("expected jwt token")
	}
}

func TestLoginSeededUserSuccess(t *testing.T) {
	app := setupTestApp(t)


	res := app.doJSON(t, http.MethodPost, "/auth/login", map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}, "")
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 200, got %d: %s", res.StatusCode, string(body))
	}

	var auth models.AuthResponse
	decodeBody(t, res.Body, &auth)
	if auth.User.Email != "test@example.com" {
		t.Fatalf("expected seeded email, got %s", auth.User.Email)
	}
}

func TestLoginWrongPasswordUnauthorized(t *testing.T) {
	app := setupTestApp(t)


	res := app.doJSON(t, http.MethodPost, "/auth/login", map[string]string{
		"email":    "test@example.com",
		"password": "wrong-password",
	}, "")
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 401, got %d: %s", res.StatusCode, string(body))
	}
}

func TestAssignedUserCanSeeProjectButCannotDeleteTask(t *testing.T) {
	app := setupTestApp(t)


	ownerToken := login(t, app, "test@example.com", "password123")
	member := register(t, app, "Member User", "member@example.com", "secret123")

	projectRes := app.doJSON(t, http.MethodPost, "/projects", map[string]string{
		"name":        "API Build",
		"description": "Integration test project",
	}, ownerToken)
	defer projectRes.Body.Close()
	if projectRes.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(projectRes.Body)
		t.Fatalf("expected 201 project create, got %d: %s", projectRes.StatusCode, string(body))
	}
	var project models.Project
	decodeBody(t, projectRes.Body, &project)

	taskRes := app.doJSON(t, http.MethodPost, "/projects/"+project.ID+"/tasks", map[string]any{
		"title":       "Create handler",
		"description": "Implement task endpoint",
		"priority":    "high",
		"assignee_id": member.User.ID,
	}, ownerToken)
	defer taskRes.Body.Close()
	if taskRes.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(taskRes.Body)
		t.Fatalf("expected 201 task create, got %d: %s", taskRes.StatusCode, string(body))
	}
	var task models.Task
	decodeBody(t, taskRes.Body, &task)

	projectsRes := app.doJSON(t, http.MethodGet, "/projects", nil, member.Token)
	defer projectsRes.Body.Close()
	if projectsRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(projectsRes.Body)
		t.Fatalf("expected 200 projects list, got %d: %s", projectsRes.StatusCode, string(body))
	}
	var projectList struct {
		Projects []models.Project `json:"projects"`
	}
	decodeBody(t, projectsRes.Body, &projectList)
	if len(projectList.Projects) != 1 || projectList.Projects[0].ID != project.ID {
		t.Fatalf("expected assigned user to see project %s", project.ID)
	}

	deleteRes := app.doJSON(t, http.MethodDelete, "/tasks/"+task.ID, nil, member.Token)
	defer deleteRes.Body.Close()
	if deleteRes.StatusCode != http.StatusForbidden {
		body, _ := io.ReadAll(deleteRes.Body)
		t.Fatalf("expected 403 on delete, got %d: %s", deleteRes.StatusCode, string(body))
	}
}

func setupTestApp(t *testing.T) *testApp {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("DATABASE_URL_TEST or DATABASE_URL is required for integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	db, err := repository.NewDB(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}

	if err := repository.RunMigrations(databaseURL); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE tasks, projects, users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
	if err := repository.Seed(ctx, db); err != nil {
		t.Fatalf("seed db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	tokenManager := appauth.NewTokenManager("test-secret", 24*time.Hour)

	server := apphttp.NewServer(apphttp.Dependencies{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		TokenManager:   tokenManager,
		AuthService:    service.NewAuthService(userRepo, tokenManager),
		ProjectService: service.NewProjectService(projectRepo, taskRepo, userRepo),
		TaskService:    service.NewTaskService(taskRepo, projectRepo, userRepo),
	})

	httpServer := httptest.NewServer(server.Routes())
	t.Cleanup(func() {
		httpServer.Close()
		db.Close()
	})
	return &testApp{server: httpServer, dbURL: databaseURL}
}

func (a *testApp) doJSON(t *testing.T, method, path string, payload any, token string) *http.Response {
	t.Helper()
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewBuffer(data)
	}

	req, err := http.NewRequest(method, a.server.URL+path, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return res
}

func login(t *testing.T, app *testApp, email, password string) string {
	t.Helper()
	res := app.doJSON(t, http.MethodPost, "/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("login failed: %d %s", res.StatusCode, string(body))
	}
	var auth models.AuthResponse
	decodeBody(t, res.Body, &auth)
	return auth.Token
}

func register(t *testing.T, app *testApp, name, email, password string) models.AuthResponse {
	t.Helper()
	res := app.doJSON(t, http.MethodPost, "/auth/register", map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	}, "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("register failed: %d %s", res.StatusCode, string(body))
	}
	var auth models.AuthResponse
	decodeBody(t, res.Body, &auth)
	return auth
}

func decodeBody(t *testing.T, body io.Reader, dst any) {
	t.Helper()
	if err := json.NewDecoder(body).Decode(dst); err != nil {
		t.Fatalf("decode body: %v", err)
	}
}
