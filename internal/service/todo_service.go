package service

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
	"github.com/Dev-Pradeep-NS/todo-api/internal/repository"
)

// TodoService enforces ownership and validation rules for todo operations.
type TodoService struct {
	repo *repository.TodoRepository
}

// NewTodoService constructs a TodoService backed by the given repository.
func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{
		repo: repo,
	}
}

var (
	// ErrInvalidInput is returned when required todo fields are missing.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound is returned when a todo does not exist.
	ErrNotFound = errors.New("todo not found")
	// ErrForbidden is returned when a todo belongs to another user.
	ErrForbidden = errors.New("forbidden")
)

func validateTodoInput(todo *models.Todo) error {
	if todo == nil || todo.Title == "" || todo.Description == "" {
		return ErrInvalidInput
	}
	return nil
}

// CreateTodoService assigns the todo to userID and persists it.
func (s *TodoService) CreateTodoService(userID uint, todo *models.Todo) error {
	if err := validateTodoInput(todo); err != nil {
		return err
	}
	todo.UserID = userID

	if err := s.repo.CreateTodo(userID, todo); err != nil {
		return fmt.Errorf("create todo: %w", err)
	}
	return nil
}

// GetTodoService returns a todo when it exists and is owned by userID.
func (s *TodoService) GetTodoService(userID uint, id uint) (*models.Todo, error) {
	todo, err := s.repo.GetTodo(id)
	if err != nil {
		return nil, fmt.Errorf("get todo: %w", err)
	}
	if todo.UserID != userID {
		return nil, ErrForbidden
	}
	return todo, nil
}

// GetTodosService lists all todos for userID.
func (s *TodoService) GetTodosService(userID uint) ([]*models.Todo, error) {
	todos, err := s.repo.GetTodosOfUser(userID)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	return todos, nil
}

// UpdateTodoService updates a todo after verifying ownership.
func (s *TodoService) UpdateTodoService(userID uint, todo *models.Todo) (*models.Todo, error) {
	if todo == nil || todo.ID == 0 {
		return nil, ErrInvalidInput
	}
	if err := validateTodoInput(todo); err != nil {
		return nil, err
	}

	rec, err := s.repo.GetTodo(todo.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get todo: %w", err)
	}
	if rec.UserID != userID {
		return nil, ErrForbidden
	}

	updateRec, err := s.repo.UpdateTodo(todo.ID, todo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update todo: %w", err)
	}
	return updateRec, nil
}

// DeleteTodoService removes a todo after verifying ownership.
func (s *TodoService) DeleteTodoService(id uint, userID uint) error {
	if id == 0 {
		return ErrInvalidInput
	}

	rec, err := s.repo.GetTodo(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("get todo: %w", err)
	}
	if rec.UserID != userID {
		return ErrForbidden
	}

	if err := s.repo.DeleteTodo(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("delete todo: %w", err)
	}
	return nil
}
