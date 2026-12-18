package store

import "time"

type PaginatedFeedQuery struct {
	Limit  int
	Offset int
	Sort   string

	Search  string
	Title   string
	Content string
	Tags    []string

	Since *time.Time
	Until *time.Time
}
