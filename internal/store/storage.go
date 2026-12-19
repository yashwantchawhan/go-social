package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Posts interface {
		Create(context.Context, *Post) error
		GetByID(context.Context, int64) (*Post, error)
		Delete(context.Context, int64) error
		Update(context.Context, *Post) error
		GetUserFeed(
			context.Context,
			int64,
			PaginatedFeedQuery,
		) ([]PostWithMetadata, error)
	}

	User interface {
		Create(context.Context, *User) error
		GetByID(context.Context, int64) (*User, error)

		GetByEmail(context.Context, string) (*User, error)

		CreateAndInvite(
			ctx context.Context,
			user *User,
			token string,
		) error

		Activate(
			ctx context.Context,
			token string,
		) error
	}

	Comments interface {
		GetByPostID(
			ctx context.Context,
			postID int64,
		) ([]Comment, error)

		Create(ctx context.Context, comment *Comment) error
	}

	Followers interface {
		Follow(
			context.Context,
			int64,
			int64,
		) error

		Unfollow(
			context.Context,
			int64,
			int64,
		) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts:     &PostStore{db},
		User:      &UserStore{db},
		Comments:  &CommentsStore{db},
		Followers: &FollowerStore{db: db},
	}
}

func withTx(
	db *sql.DB,
	ctx context.Context,
	fn func(*sql.Tx) error,
) error {

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}
