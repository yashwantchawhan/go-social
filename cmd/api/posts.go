package main

import (
	"go-practice-social/internal/store"
	"log"
	"net/http"
)

type CreatePostPayload struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

func (app *application) createPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	var payload CreatePostPayload

	if err := readJSON(w, r, &payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if payload.Tags == nil {
		payload.Tags = []string{}
	}

	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserID:  1,
	}

	ctx := r.Context()

	if err := app.store.Posts.Create(ctx, post); err != nil {
		log.Printf("failed to create post: %v", err)
		writeJSONError(w, http.StatusInternalServerError,
			"failed to create post")
		return
	}

	if err := writeJSON(w, http.StatusCreated, post); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
