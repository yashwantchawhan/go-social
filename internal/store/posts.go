package store

import (
	"context"
	"database/sql"

	"github.com/lib/pq"
)

type PostStore struct {
	db *sql.DB
}

type Post struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Title     string    `json:"title"`
	UserID    int64     `json:"user_id"`
	Tags      []string  `json:"tags"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	Comments  []Comment `json:"comments"`
}

func (s *PostStore) Create(ctx context.Context, post *Post) error {
	query := `INSERT INTO posts (content, title, user_id, tags)
	VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at
	`
	errors := s.db.QueryRowContext(
		ctx, query, post.Content, post.Title, post.UserID, pq.Array(post.Tags)).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if errors != nil {
		return errors
	}

	return nil
}

func (s *PostStore) GetByID(
	ctx context.Context,
	id int64,
) (*Post, error) {

	query := `
        SELECT id, content, title, user_id,
               tags, created_at, updated_at
        FROM posts
        WHERE id = $1
    `

	var post Post

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&post.ID,
		&post.Content,
		&post.Title,
		&post.UserID,
		pq.Array(&post.Tags),
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &post, nil
}

func (s *PostStore) Delete(
	ctx context.Context,
	id int64,
) error {

	query := `
        DELETE FROM posts
        WHERE id = $1
    `

	result, err := s.db.ExecContext(ctx, query, id)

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
}

func (s *PostStore) Update(
	ctx context.Context,
	post *Post,
) error {

	query := `
        UPDATE posts
        SET
            title = $1,
            content = $2,
            tags = $3,
            updated_at = NOW()
        WHERE id = $4
        RETURNING updated_at
    `

	err := s.db.QueryRowContext(
		ctx,
		query,
		post.Title,
		post.Content,
		pq.Array(post.Tags),
		post.ID,
	).Scan(&post.UpdatedAt)

	if err != nil {
		return err
	}

	return nil
}
