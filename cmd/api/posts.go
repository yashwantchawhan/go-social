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

// Initialize a reusable validator instance
var Validate = validator.New(
	validator.WithRequiredStructEnabled(),
)

type CreatePostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags" validate:"max=5,dive,required,max=30"`
}

func (app *application) createPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	var payload CreatePostPayload

	// Step 1: Decode JSON
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 2: Normalize input
	payload.Title = strings.TrimSpace(payload.Title)
	payload.Content = strings.TrimSpace(payload.Content)

	for i := range payload.Tags {
		payload.Tags[i] = strings.TrimSpace(payload.Tags[i])
	}

	// Step 3: Validate payload
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 4: Initialize optional tags
	if payload.Tags == nil {
		payload.Tags = []string{}
	}

	// Step 5: Map payload to database model
	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,

		// TODO: Replace after authentication
		UserID: 1,
	}

	ctx := r.Context()

	// Step 6: Save post to database
	if err := app.store.Posts.Create(ctx, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 7: Return response
	if err := writeJSON(w, http.StatusCreated, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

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

	// Step 4: Return response.
	if err := writeJSON(w, http.StatusOK, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
