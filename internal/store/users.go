package store

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Password  string `json:"-"`
	CreatedAt string `json:"created_at"`
}

type UserStore struct {
	db *sql.DB
}

func (s *UserStore) Create(ctx context.Context, user *User) error {
	query := `INSERT INTO users (username, password, email)
	VALUES ($1, $2, $3) RETURNING id, created_at
	`
	error := s.db.QueryRowContext(ctx, query, user.Username, user.Password, user.Email).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if error != nil {
		return error
	}

	return nil
}

func (s *UserStore) GetByID(
	ctx context.Context,
	userID int64,
) (*User, error) {

	ctx, cancel := context.WithTimeout(
		ctx,
		QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		SELECT id, username, email, created_at
		FROM users
		WHERE id = $1
	`

	var user User

	err := s.db.QueryRowContext(
		ctx,
		query,
		userID,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
