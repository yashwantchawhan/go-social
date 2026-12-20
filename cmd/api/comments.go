package main

import (
	"database/sql"
	"errors"
	"go-practice-social/internal/store"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type CreateCommentPayload struct {
	Content string `json:"content" validate:"required,max=1000"`
}

func (app *application) createCommentHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Step 1: Validate post ID.
	idParam := chi.URLParam(r, "postID")

	postID, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil || postID <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid post ID"),
		)
		return
	}

	// Step 2: Decode request payload.
	var payload CreateCommentPayload

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return
	}

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 3: Normalize input.
	payload.Content = strings.TrimSpace(payload.Content)

	// Step 4: Validate payload.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	// Step 5: Check whether the post exists.
	_, err = app.store.Posts.GetByID(ctx, postID)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// Step 6: Create comment model.
	comment := &store.Comment{
		PostID:  postID,
		Content: payload.Content,

		// TODO: Replace after authentication.
		UserID: actor.ID,
	}

	// Step 7: Save comment to database.
	if err := app.store.Comments.Create(ctx, comment); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 8: Return standardized JSON response.
	if err := app.jsonResponse(
		w, http.StatusCreated, comment,
	); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
