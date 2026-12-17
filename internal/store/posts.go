package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
)

const QueryTimeoutDuration = 5 * time.Second

var ErrConflict = errors.New("resource version conflict")

type PostStore struct {
	db *sql.DB
}

type PostWithMetadata struct {
	Post
	CommentsCount int64  `json:"comments_count"`
	Username      string `json:"username"`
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
	Version   int       `json:"version"`
}

func (s *PostStore) Create(
	ctx context.Context,
	post *Post,
) error {

	ctx, cancel := context.WithTimeout(
		ctx, QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		INSERT INTO posts (content, title, user_id, tags)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at, version
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		post.Content,
		post.Title,
		post.UserID,
		pq.Array(post.Tags),
	).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Version,
	)

	if err != nil {
		return err
	}

	return nil
}

func (s *PostStore) GetByID(
	ctx context.Context,
	id int64,
) (*Post, error) {

	ctx, cancel := context.WithTimeout(
		ctx, QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		SELECT id, content, title, user_id,
		       tags, created_at, updated_at, version
		FROM posts
		WHERE id = $1
	`

	var post Post

	err := s.db.QueryRowContext(
		ctx, query, id,
	).Scan(
		&post.ID,
		&post.Content,
		&post.Title,
		&post.UserID,
		pq.Array(&post.Tags),
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Version,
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

	ctx, cancel := context.WithTimeout(
		ctx, QueryTimeoutDuration,
	)
	defer cancel()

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

	ctx, cancel := context.WithTimeout(
		ctx, QueryTimeoutDuration,
	)
	defer cancel()

	query := `
		UPDATE posts
		SET title = $1,
		    content = $2,
		    tags = $3,
		    updated_at = NOW(),
		    version = version + 1
		WHERE id = $4
		  AND version = $5
		RETURNING version, updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		post.Title,
		post.Content,
		pq.Array(post.Tags),
		post.ID,
		post.Version,
	).Scan(
		&post.Version,
		&post.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrConflict
		}

		return err
	}

	return nil
}

func (s *PostStore) GetUserFeed(
	ctx context.Context,
	userID int64,
) ([]PostWithMetadata, error) {

	query := `
        SELECT
            p.id,
            p.user_id,
            p.title,
            p.content,
            p.created_at,
            p.version,
            p.tags,
            u.username,
            COUNT(c.id) AS comments_count
        FROM posts p
        JOIN users u ON u.id = p.user_id
        LEFT JOIN comments c ON c.post_id = p.id
        WHERE p.user_id = $1
        OR EXISTS (
            SELECT 1
            FROM followers f
            WHERE f.follower_id = $1
              AND f.user_id = p.user_id
        )
        GROUP BY p.id, u.username
        ORDER BY p.created_at DESC, p.id DESC
        LIMIT 20
    `

	ctx, cancel := context.WithTimeout(
		ctx,
		QueryTimeoutDuration,
	)
	defer cancel()

	rows, err := s.db.QueryContext(
		ctx,
		query,
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	feed := make([]PostWithMetadata, 0)

	for rows.Next() {

		var post PostWithMetadata

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
			&post.Version,
			pq.Array(&post.Tags),
			&post.Username,
			&post.CommentsCount,
		)

		if err != nil {
			return nil, err
		}

		feed = append(feed, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return feed, nil
}
