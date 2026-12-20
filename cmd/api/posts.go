package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-practice-social/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
)

var Validate = validator.New(
	validator.WithRequiredStructEnabled(),
)

type CreatePostPayload struct {
	Title string `json:"title" validate:"required,max=100" example:"Learning Go"`

	Content string `json:"content" validate:"required,max=1000" example:"Building a production-ready REST API"`

	Tags []string `json:"tags" validate:"max=5,dive,required,max=30" example:"golang,backend"`
}

type PostResponse struct {
	Data store.Post `json:"data"`
}

// createPostHandler godoc
// @Summary Create a new post
// @Description Creates a post with title, content and tags.
// @Tags Posts
// @Accept json
// @Produce json
// @Param payload body CreatePostPayload true "Post payload"
// @Success 201 {object} PostResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /posts [post]
func (app *application) createPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "create_post",
	)

	var payload CreatePostPayload

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return
	}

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
		UserID: actor.ID,
	}

	logger.Debugw(
		"creating post",
		"user_id", post.UserID,
		"tags_count", len(post.Tags),
	)

	// Step 6: Save post to database.
	start := time.Now()

	if err := app.store.Posts.Create(
		r.Context(), post,
	); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	logger.Infow(
		"post created successfully",
		"post_id", post.ID,
		"user_id", post.UserID,
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	// Step 7: Return standardized JSON response.
	if err := app.jsonResponse(
		w, http.StatusCreated, post,
	); err != nil {
		logger.Errorw(
			"failed to write response",
			"post_id", post.ID,
			"error", err,
		)
	}
}

// getPostHandler godoc
// @Summary Get post details
// @Description Returns a post with its comments.
// @Tags Posts
// @Produce json
// @Param postID path int true "Post ID"
// @Success 200 {object} PostResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /posts/{postID} [get]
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

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "get_post",
		"post_id", id,
	)

	ctx := r.Context()
	start := time.Now()

	logger.Debugw("fetching post")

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

	// Step 2: Fetch comments.
	comments, err := app.store.Comments.GetByPostID(ctx, id)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 3: Attach comments.
	post.Comments = comments

	logger.Debugw(
		"post fetched successfully",
		"comments_count", len(comments),
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	// Step 4: Return response.
	if err := app.jsonResponse(
		w, http.StatusOK, post,
	); err != nil {
		logger.Errorw(
			"failed to write response",
			"error", err,
		)
	}
}

// deletePostHandler godoc
// @Summary Delete a post
// @Description Deletes an existing post by ID.
// @Tags Posts
// @Param postID path int true "Post ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /posts/{postID} [delete]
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

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "delete_post",
		"post_id", id,
	)

	logger.Debugw("deleting post")

	start := time.Now()

	_, ok := app.loadAuthorizedPost(
		w,
		r,
		id,
		true,
	)

	if !ok {
		return
	}

	if err := app.store.Posts.Delete(
		r.Context(), id,
	); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	logger.Infow(
		"post deleted successfully",
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	w.WriteHeader(http.StatusNoContent)
}

// updatePostHandler godoc
// @Summary Update a post
// @Description Partially updates a post using optimistic locking.
// @Tags Posts
// @Accept json
// @Produce json
// @Param postID path int true "Post ID"
// @Param payload body UpdatePostPayload true "Update payload"
// @Success 200 {object} PostResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /posts/{postID} [patch]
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

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "update_post",
		"post_id", id,
	)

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

	// Step 4: Reject empty updates.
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

	logger.Debugw(
		"updating post",
		"has_title_update", payload.Title != nil,
		"has_content_update", payload.Content != nil,
		"has_tags_update", payload.Tags != nil,
	)

	ctx := r.Context()
	start := time.Now()

	// Step 6: Fetch and authorize the existing post.
	post, ok := app.loadAuthorizedPost(
		w,
		r,
		id,
		false,
	)

	if !ok {
		return
	}

	previousVersion := post.Version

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

	// Step 8: Update with optimistic locking.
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

	logger.Infow(
		"post updated successfully",
		"previous_version", previousVersion,
		"current_version", post.Version,
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	// Step 9: Return response.
	if err := app.jsonResponse(
		w, http.StatusOK, post,
	); err != nil {
		logger.Errorw(
			"failed to write response",
			"error", err,
		)
	}
}

func (app *application) loadAuthorizedPost(
	w http.ResponseWriter,
	r *http.Request,
	postID int64,
	allowModeration bool,
) (*store.Post, bool) {

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return nil, false
	}

	post, err := app.store.Posts.GetByID(
		r.Context(),
		postID,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}

		return nil, false
	}

	isOwner := post.UserID == actor.ID

	canModerate := allowModeration &&
		actor.Role.HasAtLeast(store.RoleModeratorLevel)

	if !isOwner && !canModerate {
		writeJSONError(
			w,
			http.StatusForbidden,
			"you are not allowed to modify this post",
		)

		return nil, false
	}

	return post, true
}
