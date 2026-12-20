package main

import (
	"errors"
	"net/http"
	"time"

	"go-practice-social/internal/store"

	"github.com/go-chi/chi/v5/middleware"
)

type FeedResponse struct {
	Data []store.PostWithMetadata `json:"data"`
}

// getUserFeedHandler godoc
// @Summary Get personalized user feed
// @Description Returns posts from the user and followed users with search, filtering and pagination.
// @Tags Feed
// @Accept json
// @Produce json
// @Param userID path int true "User ID"
// @Param limit query int false "Page size" default(10) minimum(1) maximum(20)
// @Param offset query int false "Pagination offset" default(0) minimum(0)
// @Param sort query string false "Sort direction" Enums(asc,desc) default(desc)
// @Param search query string false "Search title or content"
// @Param title query string false "Filter by title"
// @Param content query string false "Filter by content"
// @Param tags query string false "Comma-separated tags"
// @Param since query string false "Start timestamp in RFC3339 format"
// @Param until query string false "End timestamp in RFC3339 format"
// @Success 200 {object} FeedResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{userID}/feed [get]
func (app *application) getUserFeedHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Step 1: Retrieve user from context.
	user := getUserFromContext(r)

	if user == nil {
		app.internalServerError(
			w, r, errors.New("missing user context"),
		)
		return
	}

	// Step 2: Parse query parameters.
	fq, err := parseFeedQuery(r)

	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return
	}

	if user.ID != actor.ID {
		writeJSONError(
			w,
			http.StatusForbidden,
			"you cannot access another user's feed",
		)
		return
	}

	// Step 3: Create a request-scoped logger.
	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"user_id", user.ID,
		"operation", "get_user_feed",
	)

	logger.Debugw("fetching user feed",
		"limit", fq.Limit,
		"offset", fq.Offset,
		"sort", fq.Sort,
		"has_search", fq.Search != "",
		"has_title_filter", fq.Title != "",
		"has_content_filter", fq.Content != "",
		"tags_count", len(fq.Tags),
		"since", fq.Since,
		"until", fq.Until,
	)

	// Step 4: Measure database operation duration.
	start := time.Now()

	// Step 5: Fetch filtered feed.
	feed, err := app.store.Posts.GetUserFeed(
		r.Context(),
		actor.ID,
		fq,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	logger.Debugw("user feed fetched successfully",
		"posts_count", len(feed),
		"db_duration_ms", float64(time.Since(start))/
			float64(time.Millisecond),
	)

	// Step 6: Return response.
	if err := app.jsonResponse(
		w,
		http.StatusOK,
		feed,
	); err != nil {
		app.logResponseError(r, err)
	}
}
