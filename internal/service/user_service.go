// Package service implements business rules between HTTP handlers and repositories.
package service

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
	"github.com/Dev-Pradeep-NS/todo-api/internal/repository"
	"github.com/Dev-Pradeep-NS/todo-api/internal/utils"
)

// UserService handles registration and login for application users.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService constructs a UserService backed by the given repository.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

var (
	// ErrInvalidCredentials is returned when email/password do not match a stored user.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrEmailAlreadyExists is returned when registering with an email already in use.
	ErrEmailAlreadyExists = errors.New("email already registered")
)

// RegisterService validates input, ensures the email is unique, hashes the password, and persists the user.
func (s *UserService) RegisterService(user *models.User) (*models.User, error) {
	if user == nil || user.Name == "" || user.Email == "" || user.Password == "" {
		return nil, ErrInvalidInput
	}

	_, err := s.repo.GetUserByEmail(user.Email)
	if err == nil {
		return nil, ErrEmailAlreadyExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check email: %w", err)
	}

	hashed, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user.Password = hashed

	if err := s.repo.CreateUser(user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	user.Password = ""
	return user, nil
}

// LoginService verifies credentials and returns the user without the password field.
func (s *UserService) LoginService(user *models.User) (*models.User, error) {
	if user == nil || user.Email == "" || user.Password == "" {
		return nil, ErrInvalidCredentials
	}

	rec, err := s.repo.GetUserByEmail(user.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !utils.ValidatePassword([]byte(rec.Password), []byte(user.Password)) {
		return nil, ErrInvalidCredentials
	}
	rec.Password = ""
	return rec, nil
}
