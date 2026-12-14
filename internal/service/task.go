package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"secure-task-api/internal/model"
)

type TaskStore interface {
	CreateTask(ctx context.Context, t model.Task) (model.Task, error)
	// ListTasks returns the requested page and the total number of matches.
	ListTasks(ctx context.Context, f model.TaskFilter) ([]model.Task, int, error)
	TaskByID(ctx context.Context, id int64) (model.Task, error)
	UpdateTask(ctx context.Context, t model.Task) (model.Task, error)
	DeleteTask(ctx context.Context, id int64) error
}

// TaskInput is what a client may set. ID, creator and creation time are not included.
type TaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type Tasks struct{ store TaskStore }

func NewTasks(store TaskStore) *Tasks { return &Tasks{store: store} }

func (s *Tasks) Create(ctx context.Context, actor model.User, in TaskInput) (model.Task, error) {
	if in.Status == "" {
		in.Status = model.StatusPending
	}
	if err := validate(&in); err != nil {
		return model.Task{}, err
	}
	return s.store.CreateTask(ctx, model.Task{
		Title: in.Title, Description: in.Description, Status: in.Status, CreatedBy: actor.ID,
	})
}

// List returns every task to an admin and only their own tasks to a user.
// The status filter and pagination are optional and never widen that scope.
func (s *Tasks) List(ctx context.Context, actor model.User, f model.TaskFilter) ([]model.Task, int, error) {
	if f.Status != "" && !validStatus(f.Status) {
		return nil, 0, model.ValidationError{Message: "status must be Pending, In Progress or Completed"}
	}
	f.OwnerID = actor.ID
	if actor.Role == model.RoleAdmin {
		f.OwnerID = 0
	}
	return s.store.ListTasks(ctx, f)
}

func (s *Tasks) Get(ctx context.Context, actor model.User, id int64) (model.Task, error) {
	task, err := s.store.TaskByID(ctx, id)
	if err != nil {
		return model.Task{}, err
	}
	if !canAccess(actor, task) {
		return model.Task{}, model.ErrForbidden
	}
	return task, nil
}

// Update replaces the title, description and status. Ownership is checked first.
func (s *Tasks) Update(ctx context.Context, actor model.User, id int64, in TaskInput) (model.Task, error) {
	task, err := s.Get(ctx, actor, id)
	if err != nil {
		return model.Task{}, err
	}
	if err := validate(&in); err != nil {
		return model.Task{}, err
	}
	task.Title, task.Description, task.Status = in.Title, in.Description, in.Status
	return s.store.UpdateTask(ctx, task)
}

func (s *Tasks) Delete(ctx context.Context, actor model.User, id int64) error {
	if _, err := s.Get(ctx, actor, id); err != nil {
		return err
	}
	return s.store.DeleteTask(ctx, id)
}

// canAccess is the ownership rule: admins may access any task, users only their own.
func canAccess(actor model.User, task model.Task) bool {
	return actor.Role == model.RoleAdmin || (actor.Role == model.RoleUser && task.CreatedBy == actor.ID)
}

func validate(in *TaskInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	if in.Title == "" || utf8.RuneCountInString(in.Title) > 150 {
		return model.ValidationError{Message: "title is required and must be at most 150 characters"}
	}
	if utf8.RuneCountInString(in.Description) > 2000 {
		return model.ValidationError{Message: "description must be at most 2000 characters"}
	}
	if !validStatus(in.Status) {
		return model.ValidationError{Message: "status must be Pending, In Progress or Completed"}
	}
	return nil
}

func validStatus(status string) bool {
	switch status {
	case model.StatusPending, model.StatusInProgress, model.StatusCompleted:
		return true
	}
	return false
}
