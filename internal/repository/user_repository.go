// Package repository runs SQL queries against PostgreSQL for users and todos.
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
)

// UserRepository persists and loads user rows.
type UserRepository struct {
	DB *sql.DB
}

// NewUserRepository returns a repository using the shared database handle.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

// CreateUser inserts a user and sets user.ID from the database.
func (r *UserRepository) CreateUser(user *models.User) error {
	err := r.DB.QueryRow(
		`INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`,
		user.Name, user.Email, user.Password,
	).Scan(&user.ID)
	if err != nil {
		return fmt.Errorf("error while creating an record: %w", err)
	}
	return nil
}

// GetUserByEmail loads a user by email or returns sql.ErrNoRows when absent.
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.DB.QueryRow(
		`SELECT id, name, email, password FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return &user, nil
}

// GetUserByID loads a user by primary key or returns sql.ErrNoRows when absent.
func (r *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.DB.QueryRow(
		`SELECT id, name, email, password FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &user, nil
}
