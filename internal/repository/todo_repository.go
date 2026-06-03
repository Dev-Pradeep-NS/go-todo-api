package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
)

// TodoRepository persists and loads todo rows scoped by user_id.
type TodoRepository struct {
	DB *sql.DB
}

// NewTodoRepository returns a repository using the shared database handle.
func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{
		DB: db,
	}
}

// CreateTodo inserts a todo for userId and sets todo.ID from the database.
func (r *TodoRepository) CreateTodo(userId uint, todo *models.Todo) error {
	err := r.DB.QueryRow(
		`INSERT INTO todos (user_id, title, description, completed) VALUES ($1, $2, $3, $4) RETURNING id`,
		todo.UserID, todo.Title, todo.Description, todo.Completed,
	).Scan(&todo.ID)
	if err != nil {
		return fmt.Errorf("error while creating an record: %w", err)
	}
	return nil
}

// GetTodo loads a single todo by id or returns sql.ErrNoRows when absent.
func (r *TodoRepository) GetTodo(id uint) (*models.Todo, error) {
	var todo models.Todo

	if err := r.DB.QueryRow(
		`SELECT id, user_id, title, description, completed FROM todos WHERE id = $1`, id,
	).Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("get todo: %w", err)
	}

	return &todo, nil
}

// GetTodosOfUser returns all todos for a user ordered by newest first.
func (r *TodoRepository) GetTodosOfUser(userID uint) ([]*models.Todo, error) {
	var todos []*models.Todo
	rows, err := r.DB.Query(
		`SELECT id, user_id, title, description, completed FROM todos WHERE user_id = $1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("error while getting the records")
	}
	defer rows.Close()
	for rows.Next() {
		var todo models.Todo
		err := rows.Scan(
			&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed,
		)
		if err != nil {
			return nil, err
		}
		t := todo
		todos = append(todos, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return todos, nil
}

// UpdateTodo updates mutable fields and reloads the row by id.
func (r *TodoRepository) UpdateTodo(id uint, todo *models.Todo) (*models.Todo, error) {
	_, err := r.DB.Exec(
		`UPDATE todos SET title = $1, description = $2, completed = $3 WHERE id = $4`,
		todo.Title, todo.Description, todo.Completed, id,
	)
	if err != nil {
		return nil, fmt.Errorf("error while updating the todo")
	}
	return r.GetTodo(id)
}

// DeleteTodo removes a todo by id or returns sql.ErrNoRows when nothing was deleted.
func (r *TodoRepository) DeleteTodo(id uint) error {
	result, err := r.DB.Exec(
		`DELETE FROM todos WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("error while deleting the record")
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
