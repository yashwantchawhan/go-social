package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

var (
	ErrDuplicateUser = errors.New(
		"username or email already exists",
	)

	ErrInvalidToken = errors.New(
		"invalid or expired activation token",
	)
)

type User struct {
	ID        int64    `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Password  password `json:"-"`
	IsActive  bool     `json:"is_active"`
	CreatedAt string   `json:"created_at"`
}

type UserStore struct {
	db *sql.DB
}

func (s *UserStore) Create(
	ctx context.Context,
	user *User,
) error {

	ctx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	return withTx(
		s.db,
		ctx,
		func(tx *sql.Tx) error {
			return s.create(ctx, tx, user)
		},
	)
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
func (s *UserStore) create(
	ctx context.Context,
	tx *sql.Tx,
	user *User,
) error {

	query := `
		INSERT INTO users (
			username,
			email,
			password,
			is_active
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	err := tx.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.Email,
		string(user.Password.hash),
		user.IsActive,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		var pqErr *pq.Error

		if errors.As(err, &pqErr) &&
			pqErr.Code == "23505" {
			return ErrDuplicateUser
		}

		return err
	}

	return nil
}

func (s *UserStore) CreateAndInvite(
	ctx context.Context,
	user *User,
	token string,
) error {

	ctx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	return withTx(
		s.db,
		ctx,
		func(tx *sql.Tx) error {

			user.IsActive = false

			// Step 1: Create user.
			if err := s.create(ctx, tx, user); err != nil {
				return err
			}

			// Step 2: Create invitation.
			if err := s.createUserInvitation(
				ctx,
				tx,
				token,
				user.ID,
			); err != nil {
				return err
			}

			return nil
		},
	)
}

func (s *UserStore) createUserInvitation(
	ctx context.Context,
	tx *sql.Tx,
	token string,
	userID int64,
) error {

	query := `
		INSERT INTO user_invitations (
			token,
			user_id,
			expiry
		)
		VALUES ($1, $2, $3)
	`

	expiry := time.Now().UTC().Add(
		24 * time.Hour,
	)

	_, err := tx.ExecContext(
		ctx,
		query,
		token,
		userID,
		expiry,
	)

	return err
}

func (s *UserStore) Activate(
	ctx context.Context,
	token string,
) error {

	ctx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	return withTx(
		s.db,
		ctx,
		func(tx *sql.Tx) error {

			var userID int64

			// Step 1: Consume valid invitation.
			query := `
				DELETE FROM user_invitations
				WHERE token = $1
				AND expiry > NOW()
				RETURNING user_id
			`

			err := tx.QueryRowContext(
				ctx,
				query,
				token,
			).Scan(&userID)

			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrInvalidToken
				}

				return err
			}

			// Step 2: Activate user.
			query = `
				UPDATE users
				SET is_active = TRUE
				WHERE id = $1
			`

			result, err := tx.ExecContext(
				ctx,
				query,
				userID,
			)

			if err != nil {
				return err
			}

			rows, err := result.RowsAffected()

			if err != nil {
				return err
			}

			if rows == 0 {
				return sql.ErrNoRows
			}

			return nil
		},
	)
}
