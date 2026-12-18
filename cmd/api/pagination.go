package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-practice-social/internal/store"
)

func parseFeedQuery(
	r *http.Request,
) (store.PaginatedFeedQuery, error) {

	qs := r.URL.Query()

	log.Printf("Query parameters: %#v", qs)
	log.Printf("Raw search value: %q", qs.Get("search"))

	fq := store.PaginatedFeedQuery{
		Limit:   10,
		Offset:  0,
		Sort:    "desc",
		Tags:    []string{},
		Search:  strings.TrimSpace(qs.Get("search")),
		Title:   strings.TrimSpace(qs.Get("title")),
		Content: strings.TrimSpace(qs.Get("content")),
	}

	// Limit
	if value := qs.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)

		if err != nil || limit < 1 || limit > 20 {
			return fq, fmt.Errorf("invalid limit")
		}

		fq.Limit = limit
	}

	// Offset
	if value := qs.Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)

		if err != nil || offset < 0 {
			return fq, fmt.Errorf("invalid offset")
		}

		fq.Offset = offset
	}

	// Sort
	if value := qs.Get("sort"); value != "" {
		value = strings.ToLower(value)

		if value != "asc" && value != "desc" {
			return fq, fmt.Errorf("invalid sort")
		}

		fq.Sort = value
	}

	// Tags
	if value := qs.Get("tags"); value != "" {
		for _, tag := range strings.Split(value, ",") {
			tag = strings.TrimSpace(tag)

			if tag != "" {
				fq.Tags = append(fq.Tags, tag)
			}
		}
	}

	// Since
	if value := qs.Get("since"); value != "" {
		since, err := time.Parse(time.RFC3339, value)

		if err != nil {
			return fq, fmt.Errorf("invalid since timestamp")
		}

		fq.Since = &since
	}

	// Until
	if value := qs.Get("until"); value != "" {
		until, err := time.Parse(time.RFC3339, value)

		if err != nil {
			return fq, fmt.Errorf("invalid until timestamp")
		}

		fq.Until = &until
	}

	// Validate date range
	if fq.Since != nil && fq.Until != nil {
		if fq.Since.After(*fq.Until) {
			return fq, fmt.Errorf("invalid date range")
		}
	}

	log.Printf("Final parsed query: %+v", fq)

	return fq, nil
}
