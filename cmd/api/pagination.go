package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go-practice-social/internal/store"
)

func parseFeedQuery(r *http.Request) (store.PaginatedFeedQuery, error) {

	fq := store.PaginatedFeedQuery{
		Limit:  20,
		Offset: 0,
		Sort:   "desc",
	}

	qs := r.URL.Query()

	// Parse limit
	if limit := qs.Get("limit"); limit != "" {
		l, err := strconv.Atoi(limit)
		if err != nil {
			return fq, fmt.Errorf("invalid limit")
		}

		fq.Limit = l
	}

	// Parse offset
	if offset := qs.Get("offset"); offset != "" {
		o, err := strconv.Atoi(offset)
		if err != nil {
			return fq, fmt.Errorf("invalid offset")
		}

		fq.Offset = o
	}

	// Parse sort
	if sort := qs.Get("sort"); sort != "" {
		fq.Sort = strings.ToLower(sort)
	}

	// Validate
	if fq.Limit < 1 || fq.Limit > 20 {
		return fq, fmt.Errorf("limit must be between 1 and 20")
	}

	if fq.Offset < 0 {
		return fq, fmt.Errorf("offset must be greater than or equal to 0")
	}

	if fq.Sort != "asc" && fq.Sort != "desc" {
		return fq, fmt.Errorf("sort must be asc or desc")
	}

	return fq, nil
}
