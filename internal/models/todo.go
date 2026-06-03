package models

import "time"

// Todo is a task belonging to a user. User may be populated for joined queries.
type Todo struct {
	ID          uint       `json:"id"`
	UserID      uint       `json:"user_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	User        *User      `json:"user,omitempty"`
}
