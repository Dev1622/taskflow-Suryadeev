package service

import (
	"context"
	"net/mail"
	"strings"

	"taskflow/backend/internal/auth"
	"taskflow/backend/internal/models"
	"taskflow/backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users  *repository.UserRepository
	tokens *auth.TokenManager
}

func NewAuthService(users *repository.UserRepository, tokens *auth.TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest) (models.AuthResponse, error) {
	fields := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		fields["name"] = "is required"
	}
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	} else if _, err := mail.ParseAddress(req.Email); err != nil {
		fields["email"] = "is invalid"
	}
	if strings.TrimSpace(req.Password) == "" {
		fields["password"] = "is required"
	} else if len(req.Password) < 8 {
		fields["password"] = "must be at least 8 characters"
	}
	if len(fields) > 0 {
		return models.AuthResponse{}, ValidationError{Fields: fields}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return models.AuthResponse{}, err
	}

	user, err := s.users.Create(ctx, strings.TrimSpace(req.Name), strings.ToLower(strings.TrimSpace(req.Email)), string(hash))
	if err != nil {
		if repository.IsUniqueViolation(err) {
			return models.AuthResponse{}, ValidationError{Fields: map[string]string{"email": "has already been taken"}}
		}
		return models.AuthResponse{}, err
	}

	token, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return models.AuthResponse{}, err
	}

	user.Password = ""
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (models.AuthResponse, error) {
	fields := map[string]string{}
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	}
	if strings.TrimSpace(req.Password) == "" {
		fields["password"] = "is required"
	}
	if len(fields) > 0 {
		return models.AuthResponse{}, ValidationError{Fields: fields}
	}

	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.AuthResponse{}, UnauthorizedError{}
		}
		return models.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return models.AuthResponse{}, UnauthorizedError{}
	}

	token, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return models.AuthResponse{}, err
	}

	user.Password = ""
	return models.AuthResponse{Token: token, User: user}, nil
}
