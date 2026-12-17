package main

import "net/http"

func (app *application) getUserFeedHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	fq, err := parseFeedQuery(r)

	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	// Temporary user ID until authentication
	userID := int64(1)

	feed, err := app.store.Posts.GetUserFeed(
		ctx,
		userID,
		fq,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, feed); err != nil {
		app.internalServerError(w, r, err)
	}
}
