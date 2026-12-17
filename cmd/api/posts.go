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
	"github.com/go-playground/validator/v10"
)

// Initialize a reusable validator instance.
var Validate = validator.New(
	validator.WithRequiredStructEnabled(),
)

type CreatePostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags" validate:"max=5,dive,required,max=30"`
}

// Create a new post.
func (app *application) createPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	var payload CreatePostPayload

	// Step 1: Decode JSON.
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 2: Normalize input.
	payload.Title = strings.TrimSpace(payload.Title)
	payload.Content = strings.TrimSpace(payload.Content)

	for i := range payload.Tags {
		payload.Tags[i] = strings.TrimSpace(payload.Tags[i])
	}

	// Step 3: Validate payload.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 4: Initialize optional tags.
	if payload.Tags == nil {
		payload.Tags = []string{}
	}

	// Step 5: Map payload to database model.
	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,

		// TODO: Replace after authentication.
		UserID: 1,
	}

	ctx := r.Context()

	// Step 6: Save post to database.
	if err := app.store.Posts.Create(ctx, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 7: Return standardized JSON response.
	if err := app.jsonResponse(w, http.StatusCreated, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// Get a post by ID, including comments.
func (app *application) getPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	idParam := chi.URLParam(r, "postID")

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil || id <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid post ID"),
		)
		return
	}

	ctx := r.Context()

	// Step 1: Fetch post.
	post, err := app.store.Posts.GetByID(ctx, id)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// Step 2: Fetch comments for this post.
	comments, err := app.store.Comments.GetByPostID(ctx, id)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 3: Attach comments to the post.
	post.Comments = comments

	// Step 4: Return standardized JSON response.
	if err := app.jsonResponse(w, http.StatusOK, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// Delete a post by ID.
func (app *application) deletePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	idParam := chi.URLParam(r, "postID")

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil || id <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid post ID"),
		)
		return
	}

	ctx := r.Context()

	// Delete post from database.
	if err := app.store.Posts.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// Return 204 No Content without a response body.
	w.WriteHeader(http.StatusNoContent)
}

// Partially update an existing post.
func (app *application) updatePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Step 1: Validate post ID.
	idParam := chi.URLParam(r, "postID")

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil || id <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid post ID"),
		)
		return
	}

	// Step 2: Read request payload.
	var payload UpdatePostPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 3: Normalize input.
	if payload.Title != nil {
		*payload.Title = strings.TrimSpace(*payload.Title)
	}

	if payload.Content != nil {
		*payload.Content = strings.TrimSpace(*payload.Content)
	}

	if payload.Tags != nil {
		for i := range *payload.Tags {
			(*payload.Tags)[i] = strings.TrimSpace(
				(*payload.Tags)[i],
			)
		}
	}

	// Step 4: Reject empty update requests.
	if payload.Title == nil &&
		payload.Content == nil &&
		payload.Tags == nil {

		app.badRequestResponse(
			w, r, errors.New("no fields provided for update"),
		)
		return
	}

	// Step 5: Validate payload.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	// Step 6: Fetch existing post.
	post, err := app.store.Posts.GetByID(ctx, id)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// Step 7: Apply partial updates.
	if payload.Title != nil {
		post.Title = *payload.Title
	}

	if payload.Content != nil {
		post.Content = *payload.Content
	}

	if payload.Tags != nil {
		post.Tags = *payload.Tags
	}
	// Step 8: Update database with optimistic locking.
	if err := app.store.Posts.Update(ctx, post); err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			app.conflictResponse(w, r, err)

		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// Step 9: Return standardized JSON response.
	if err := app.jsonResponse(w, http.StatusOK, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
