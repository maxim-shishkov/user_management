package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"user_management/users"
)

type Users struct {
	conn Conn
}

type Conn interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Begin(ctx context.Context) (pgx.Tx, error)
}

func NewUsers(conn Conn) *Users {
	return &Users{conn: conn}
}

var ErrNotFound = errors.New("not found")

func (storage *Users) Insert(ctx context.Context, user *users.User) error {
	_, err := storage.conn.Exec(ctx, `INSERT INTO users (id, name, email, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		user.ID, user.Name, user.Email, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

func (storage *Users) Update(ctx context.Context, user *users.User) error {
	var (
		setParts []string
		args     []interface{}
		argIdx   = 1
	)

	if user.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *user.Name)
		argIdx++
	}
	if user.Email != nil {
		setParts = append(setParts, fmt.Sprintf("email = $%d", argIdx))
		args = append(args, *user.Email)
		argIdx++
	}

	if len(setParts) == 0 {
		return nil
	}

	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIdx))
	args = append(args, user.UpdatedAt)
	argIdx++

	args = append(args, user.ID)
	query := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d`, strings.Join(setParts, ", "), argIdx)

	_, err := storage.conn.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (storage *Users) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := storage.conn.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (storage *Users) GetByID(ctx context.Context, id uuid.UUID) (*users.User, error) {
	row, err := storage.conn.Query(ctx, `SELECT id, name, email, created_at, updated_at FROM users WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("db.Query: %w", err)
	}

	user, err := pgx.CollectExactlyOneRow(row, pgx.RowToStructByName[users.User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &user, nil
}

func (storage *Users) All(ctx context.Context) ([]users.User, error) {
	rows, err := storage.conn.Query(ctx, `SELECT id, name, email, created_at, updated_at FROM users`)
	if err != nil {
		return nil, fmt.Errorf("db.Query: %w", err)
	}
	us, err := pgx.CollectRows(rows, pgx.RowToStructByName[users.User])
	if err != nil {
		return nil, fmt.Errorf("db.Query: %w", err)
	}

	return us, nil
}
