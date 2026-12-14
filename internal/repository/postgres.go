// Package repository reads and writes PostgreSQL. All queries are parameterized.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"secure-task-api/internal/model"
)

type Postgres struct{ db *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{db: db} }

const (
	userColumns = `id, name, email, password_hash, role, created_at`
	taskColumns = `id, title, description, status, created_by, created_at`
)

type scanner interface{ Scan(dest ...any) error }

func scanUser(row scanner) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	return u, mapError(err)
}

func scanTask(row scanner) (model.Task, error) {
	var t model.Task
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedBy, &t.CreatedAt)
	return t, mapError(err)
}

func mapError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return model.ErrEmailTaken
	}
	return err
}

func (p *Postgres) CreateUser(ctx context.Context, u model.User) (model.User, error) {
	return scanUser(p.db.QueryRowContext(ctx,
		`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4)
		 RETURNING `+userColumns, u.Name, u.Email, u.PasswordHash, u.Role))
}

func (p *Postgres) UserByEmail(ctx context.Context, email string) (model.User, error) {
	return scanUser(p.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

func (p *Postgres) UserByID(ctx context.Context, id int64) (model.User, error) {
	return scanUser(p.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (p *Postgres) ListUsers(ctx context.Context) ([]model.User, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []model.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (p *Postgres) UpdateUserRole(ctx context.Context, id int64, role string) (model.User, error) {
	return scanUser(p.db.QueryRowContext(ctx,
		`UPDATE users SET role = $1 WHERE id = $2 RETURNING `+userColumns, role, id))
}

func (p *Postgres) CreateTask(ctx context.Context, t model.Task) (model.Task, error) {
	return scanTask(p.db.QueryRowContext(ctx,
		`INSERT INTO tasks (title, description, status, created_by) VALUES ($1, $2, $3, $4)
		 RETURNING `+taskColumns, t.Title, t.Description, t.Status, t.CreatedBy))
}

func (p *Postgres) ListTasks(ctx context.Context, f model.TaskFilter) ([]model.Task, int, error) {
	const where = ` FROM tasks WHERE ($1::bigint = 0 OR created_by = $1::bigint) AND ($2::text = '' OR status = $2::text)`

	var total int
	if err := p.db.QueryRowContext(ctx, `SELECT count(*)`+where, f.OwnerID, f.Status).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := 0
	if f.Limit > 0 {
		offset = (f.Page - 1) * f.Limit
	}
	// A limit of 0 becomes NULL, which PostgreSQL treats as "no limit".
	rows, err := p.db.QueryContext(ctx,
		`SELECT `+taskColumns+where+` ORDER BY id LIMIT NULLIF($3::int, 0) OFFSET $4::int`,
		f.OwnerID, f.Status, f.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	tasks := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, t)
	}
	return tasks, total, rows.Err()
}

func (p *Postgres) TaskByID(ctx context.Context, id int64) (model.Task, error) {
	return scanTask(p.db.QueryRowContext(ctx, `SELECT `+taskColumns+` FROM tasks WHERE id = $1`, id))
}

func (p *Postgres) UpdateTask(ctx context.Context, t model.Task) (model.Task, error) {
	return scanTask(p.db.QueryRowContext(ctx,
		`UPDATE tasks SET title = $1, description = $2, status = $3 WHERE id = $4
		 RETURNING `+taskColumns, t.Title, t.Description, t.Status, t.ID))
}

func (p *Postgres) DeleteTask(ctx context.Context, id int64) error {
	res, err := p.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
