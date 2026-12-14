// Package service holds the business rules, including every authorization check.
package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"secure-task-api/internal/model"
)

type UserStore interface {
	CreateUser(ctx context.Context, u model.User) (model.User, error)
	UserByEmail(ctx context.Context, email string) (model.User, error)
	UserByID(ctx context.Context, id int64) (model.User, error)
	ListUsers(ctx context.Context) ([]model.User, error)
	UpdateUserRole(ctx context.Context, id int64, role string) (model.User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Matches(hash, password string) bool
}

type Users struct {
	store  UserStore
	hasher PasswordHasher
	// dummyHash is compared when an email is unknown, so that a wrong email
	// takes about as long as a wrong password.
	dummyHash string
}

func NewUsers(store UserStore, hasher PasswordHasher) (*Users, error) {
	dummy, err := hasher.Hash("placeholder-password")
	if err != nil {
		return nil, err
	}
	return &Users{store: store, hasher: hasher, dummyHash: dummy}, nil
}

// Register creates a normal user. The role is never taken from the client.
func (s *Users) Register(ctx context.Context, name, email, password string) (model.User, error) {
	return s.create(ctx, name, email, password, model.RoleUser)
}

// EnsureAdmin creates the first admin account if the email is not registered yet.
// An existing account is never changed.
func (s *Users) EnsureAdmin(ctx context.Context, name, email, password string) (created bool, err error) {
	_, err = s.create(ctx, name, email, password, model.RoleAdmin)
	if errors.Is(err, model.ErrEmailTaken) {
		return false, nil
	}
	return err == nil, err
}

func (s *Users) create(ctx context.Context, name, email, password, role string) (model.User, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)

	if n := utf8.RuneCountInString(name); n < 2 || n > 100 {
		return model.User{}, model.ValidationError{Message: "name must be 2 to 100 characters"}
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		return model.User{}, model.ValidationError{Message: "email must be a valid email address"}
	}
	// bcrypt only uses the first 72 bytes, so longer passwords are rejected.
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return model.User{}, model.ValidationError{Message: "password must be at least 8 characters and at most 72 bytes"}
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return model.User{}, err
	}
	return s.store.CreateUser(ctx, model.User{Name: name, Email: email, PasswordHash: hash, Role: role})
}

// Authenticate returns the user for a correct email and password.
// Unknown email and wrong password give the same error.
func (s *Users) Authenticate(ctx context.Context, email, password string) (model.User, error) {
	if strings.TrimSpace(email) == "" || password == "" {
		return model.User{}, model.ValidationError{Message: "email and password are required"}
	}
	user, err := s.store.UserByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, model.ErrNotFound) {
		s.hasher.Matches(s.dummyHash, password)
		return model.User{}, model.ErrInvalidCredentials
	}
	if err != nil {
		return model.User{}, err
	}
	if !s.hasher.Matches(user.PasswordHash, password) {
		return model.User{}, model.ErrInvalidCredentials
	}
	return user, nil
}

func (s *Users) ByID(ctx context.Context, id int64) (model.User, error) {
	return s.store.UserByID(ctx, id)
}

// List is an admin-only operation.
func (s *Users) List(ctx context.Context, actor model.User) ([]model.User, error) {
	if actor.Role != model.RoleAdmin {
		return nil, model.ErrForbidden
	}
	return s.store.ListUsers(ctx)
}

// ChangeRole is an admin-only operation.
func (s *Users) ChangeRole(ctx context.Context, actor model.User, id int64, role string) (model.User, error) {
	if actor.Role != model.RoleAdmin {
		return model.User{}, model.ErrForbidden
	}
	if role != model.RoleAdmin && role != model.RoleUser {
		return model.User{}, model.ValidationError{Message: "role must be admin or user"}
	}
	if actor.ID == id {
		return model.User{}, model.ValidationError{Message: "you cannot change your own role"}
	}
	return s.store.UpdateUserRole(ctx, id, role)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
