// Package model holds the data types shared by all layers.
package model

import (
	"errors"
	"time"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	StatusPending    = "Pending"
	StatusInProgress = "In Progress"
	StatusCompleted  = "Completed"
)

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // never sent to clients
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// TaskFilter selects tasks for a list request. Zero values mean "no restriction".
type TaskFilter struct {
	OwnerID int64
	Status  string
	Page    int
	Limit   int
}

var (
	ErrNotFound           = errors.New("resource not found")
	ErrForbidden          = errors.New("you do not have permission to perform this action")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// ValidationError describes bad input from the client.
type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }
