package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"go-practice-social/internal/store"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type userContextKey string

const userCtx userContextKey = "user"

type FollowUserPayload struct {
	UserID int64 `json:"user_id"`
}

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

	if err := app.jsonResponse(
		w,
		http.StatusOK,
		user,
	); err != nil {
		app.internalServerError(w, r, err)
	}
}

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

	if err := json.NewDecoder(r.Body).
		Decode(&payload); err != nil {

		app.badRequestResponse(w, r, err)
		return
	}

	if payload.UserID <= 0 {
		app.badRequestResponse(
			w,
			r,
			errors.New("invalid follower ID"),
		)
		return
	}

	if payload.UserID == user.ID {
		app.badRequestResponse(
			w,
			r,
			errors.New("cannot follow yourself"),
		)
		return
	}

	err := app.store.Followers.Follow(
		r.Context(),
		payload.UserID,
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

	w.WriteHeader(http.StatusNoContent)
}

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

	if err := json.NewDecoder(r.Body).
		Decode(&payload); err != nil {

		app.badRequestResponse(w, r, err)
		return
	}

	if payload.UserID <= 0 {
		app.badRequestResponse(
			w,
			r,
			errors.New("invalid follower ID"),
		)
		return
	}

	if payload.UserID == user.ID {
		app.badRequestResponse(
			w, r, errors.New("cannot unfollow yourself"),
		)
		return
	}

	err := app.store.Followers.Unfollow(
		r.Context(),
		payload.UserID,
		user.ID,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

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
					w,
					r,
					errors.New("invalid user ID"),
				)
				return
			}

			ctx := r.Context()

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
