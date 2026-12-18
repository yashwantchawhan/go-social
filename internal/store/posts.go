package store

import (
	"context"
	"database/sql"
	"errors"
	"log"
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
	User          User `json:"user"`
	CommentsCount int  `json:"comments_count"`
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
	fq PaginatedFeedQuery,
) ([]PostWithMetadata, error) {

	// Only allow valid SQL sort directions.
	sort := "DESC"

	if fq.Sort == "asc" {
		sort = "ASC"
	}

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

        WHERE (
            p.user_id = $1
            OR EXISTS (
                SELECT 1
                FROM followers f
                WHERE f.follower_id = $1
                AND f.user_id = p.user_id
            )
        )

        AND (
            $4 = ''
            OR p.title ILIKE '%' || $4 || '%'
            OR p.content ILIKE '%' || $4 || '%'
        )

        AND (
            $5 = ''
            OR p.title ILIKE '%' || $5 || '%'
        )

        AND (
            $6 = ''
            OR p.content ILIKE '%' || $6 || '%'
        )

        AND (
            COALESCE(cardinality($7::text[]), 0) = 0
            OR p.tags && $7::text[]
        )

        AND (
            $8::timestamptz IS NULL
            OR p.created_at >= $8::timestamptz
        )

        AND (
            $9::timestamptz IS NULL
            OR p.created_at <= $9::timestamptz
        )

        GROUP BY p.id, u.username

        ORDER BY p.created_at ` + sort + `,
                 p.id ` + sort + `

        LIMIT $2 OFFSET $3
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
		fq.Limit,
		fq.Offset,
		fq.Search,
		fq.Title,
		fq.Content,
		pq.Array(fq.Tags),
		fq.Since,
		fq.Until,
	)

	log.Printf(
		"SQL parameters: userID=%d, limit=%d, offset=%d, search=%q, title=%q, content=%q, tags=%v",
		userID,
		fq.Limit,
		fq.Offset,
		fq.Search,
		fq.Title,
		fq.Content,
		fq.Tags,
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
			&post.User.Username,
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
