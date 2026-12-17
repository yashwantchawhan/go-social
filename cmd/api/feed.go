package main

import "net/http"

func (app *application) getUserFeedHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	ctx := r.Context()

	// Temporary until authentication
	// is implemented.
	userID := int64(1)

	posts, err := app.store.Posts.GetUserFeed(
		ctx,
		userID,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(
		w,
		http.StatusOK,
		posts,
	); err != nil {
		app.internalServerError(w, r, err)
	}
}
