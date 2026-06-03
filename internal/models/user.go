// Package models defines domain structs shared by handlers, services, and repositories.
package models

import "time"

// User represents an account that owns todos. Password is omitted from JSON responses.
type User struct {
	ID        uint       `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
