package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Posts interface {
		Create(context.Context, *Post) error
		GetByID(context.Context, int64) (*Post, error)
	}

	User interface {
		Create(context.Context, *User) error
	}

	Comments interface {
		GetByPostID(
			ctx context.Context,
			postID int64,
		) ([]Comment, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts:    &PostStore{db},
		User:     &UserStore{db},
		Comments: &CommentsStore{db},
	}
}
