package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

type FollowerStore struct {
	db *sql.DB
}

var ErrFollowerUserNotFound = errors.New(
	"user or follower not found",
)

type FollowUserPayload struct {
	UserID int64 `json:"user_id"`
}

func (s *FollowerStore) Follow(
	ctx context.Context,
	followerID int64,
	userID int64,
) error {

	ctx, cancel := context.WithTimeout(
		ctx,
		QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		INSERT INTO followers (
			user_id,
			follower_id
		)
		VALUES ($1, $2)
		ON CONFLICT (user_id, follower_id)
		DO NOTHING
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		userID,
		followerID,
	)

	if err != nil {
		var pqErr *pq.Error

		if errors.As(err, &pqErr) {
			if pqErr.Code == "23503" {
				return ErrFollowerUserNotFound
			}
		}

		return err
	}

	return nil
}

func (s *FollowerStore) Unfollow(
	ctx context.Context,
	followerID int64,
	userID int64,
) error {

	ctx, cancel := context.WithTimeout(
		ctx,
		QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		DELETE FROM followers
		WHERE user_id = $1
		  AND follower_id = $2
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		userID,
		followerID,
	)

	return err
}
