package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go-practice-social/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type userContextKey string

const userCtx userContextKey = "user"

type FollowUserPayload struct {
	UserID int64 `json:"user_id" example:"1"`
}

type UserResponse struct {
	Data store.User `json:"data"`
}

// getUserHandler godoc
// @Summary Get user details
// @Description Returns a user by ID.
// @Tags Users
// @Produce json
// @Param userID path int true "User ID"
// @Success 200 {object} UserResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{userID} [get]
func (app *application) getUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := getUserFromContext(r)

	if user == nil {
		app.internalServerError(
			w, r, errors.New("missing user context"),
		)
		return
	}

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "get_user",
		"user_id", user.ID,
	)

	logger.Debugw("returning user details")

	if err := app.jsonResponse(
		w, http.StatusOK, user,
	); err != nil {
		logger.Errorw(
			"failed to write response",
			"error", err,
		)
	}
}

// followUserHandler godoc
// @Summary Follow a user
// @Description Creates a follower relationship.
// @Tags Users
// @Accept json
// @Param userID path int true "User to follow"
// @Param payload body FollowUserPayload true "Follower payload"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{userID}/follow [put]
func (app *application) followUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := getUserFromContext(r)

	if user == nil {
		app.internalServerError(
			w, r, errors.New("missing user context"),
		)
		return
	}

	var payload FollowUserPayload

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return
	}

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if payload.UserID <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid follower ID"),
		)
		return
	}

	if payload.UserID != actor.ID {
		writeJSONError(
			w,
			http.StatusForbidden,
			"cannot perform this action for another user",
		)
		return
	}

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "follow_user",
		"follower_id", payload.UserID,
		"target_user_id", user.ID,
	)

	logger.Debugw("creating follower relationship")

	start := time.Now()

	err := app.store.Followers.Follow(
		r.Context(),
		actor.ID,
		user.ID,
	)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrFollowerUserNotFound):
			app.notFoundResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	logger.Infow(
		"user followed successfully",
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	w.WriteHeader(http.StatusNoContent)
}

// unfollowUserHandler godoc
// @Summary Unfollow a user
// @Description Removes a follower relationship.
// @Tags Users
// @Accept json
// @Param userID path int true "User to unfollow"
// @Param payload body FollowUserPayload true "Follower payload"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{userID}/unfollow [put]
func (app *application) unfollowUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := getUserFromContext(r)

	if user == nil {
		app.internalServerError(
			w, r, errors.New("missing user context"),
		)
		return
	}

	var payload FollowUserPayload

	actor, ok := requireAuthenticatedActor(w, r)

	if !ok {
		return
	}

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if payload.UserID <= 0 {
		app.badRequestResponse(
			w, r, errors.New("invalid follower ID"),
		)
		return
	}

	if payload.UserID != actor.ID {
		writeJSONError(
			w,
			http.StatusForbidden,
			"cannot perform this action for another user",
		)
		return
	}

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "unfollow_user",
		"follower_id", payload.UserID,
		"target_user_id", user.ID,
	)

	logger.Debugw("removing follower relationship")

	start := time.Now()

	err := app.store.Followers.Unfollow(
		r.Context(),
		actor.ID,
		user.ID,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	logger.Infow(
		"user unfollowed successfully",
		"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
	)

	w.WriteHeader(http.StatusNoContent)
}

func (app *application) usersContextMiddleware(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			idParam := chi.URLParam(r, "userID")

			userID, err := strconv.ParseInt(
				idParam, 10, 64,
			)

			if err != nil || userID <= 0 {
				app.badRequestResponse(
					w, r, errors.New("invalid user ID"),
				)
				return
			}

			ctx := r.Context()

			logger := app.logger.With(
				"request_id", middleware.GetReqID(ctx),
				"operation", "load_user_context",
				"user_id", userID,
			)

			logger.Debugw("loading user context")

			start := time.Now()

			user, err := app.store.User.GetByID(
				ctx,
				userID,
			)

			if err != nil {
				switch {
				case errors.Is(err, sql.ErrNoRows):
					app.notFoundResponse(w, r, err)

				default:
					app.internalServerError(w, r, err)
				}
				return
			}

			logger.Debugw(
				"user context loaded successfully",
				"db_duration_ms", float64(time.Since(start))/float64(time.Millisecond),
			)

			ctx = context.WithValue(
				ctx,
				userCtx,
				user,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

func getUserFromContext(r *http.Request) *store.User {
	user, _ := r.Context().Value(userCtx).(*store.User)
	return user
}

func (app *application) getMeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	user, ok := getAuthenticatedUser(r.Context())

	if !ok {
		writeJWTUnauthorized(w, false)
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	response := RegistrationData{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		IsActive: user.IsActive,
	}

	if err := app.jsonResponse(
		w,
		http.StatusOK,
		response,
	); err != nil {
		app.logger.Errorw(
			"failed to write user response",
			"error", err,
		)
	}
}
