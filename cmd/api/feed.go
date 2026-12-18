package main

import (
	"errors"
	"log"
	"net/http"
)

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

	// Step 3: Debug request parameters.
	log.Printf("Raw query: %s", r.URL.RawQuery)
	log.Printf("User ID: %d", user.ID)
	log.Printf("Feed query: %+v", fq)

	// Step 4: Fetch filtered feed.
	feed, err := app.store.Posts.GetUserFeed(
		r.Context(),
		user.ID,
		fq,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	log.Printf("Total returned posts: %d", len(feed))

	// Step 5: Return response.
	if err := app.jsonResponse(
		w, http.StatusOK, feed,
	); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
