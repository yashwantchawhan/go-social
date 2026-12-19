package main

import (
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

func (app *application) internalServerError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	app.logger.Errorw("internal server error",
		"request_id", middleware.GetReqID(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"status", http.StatusInternalServerError,
		"error", err,
	)

	if writeErr := writeJSONError(
		w,
		http.StatusInternalServerError,
		"the server encountered a problem",
	); writeErr != nil {
		app.logResponseError(r, writeErr)
	}
}

func (app *application) badRequestResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	app.logger.Warnw("bad request",
		"request_id", middleware.GetReqID(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"status", http.StatusBadRequest,
		"error", err,
	)

	if writeErr := writeJSONError(
		w,
		http.StatusBadRequest,
		err.Error(),
	); writeErr != nil {
		app.logResponseError(r, writeErr)
	}
}

func (app *application) notFoundResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	app.logger.Warnw("resource not found",
		"request_id", middleware.GetReqID(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"status", http.StatusNotFound,
		"error", err,
	)

	if writeErr := writeJSONError(
		w,
		http.StatusNotFound,
		"resource not found",
	); writeErr != nil {
		app.logResponseError(r, writeErr)
	}
}

func (app *application) conflictResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	app.logger.Warnw("resource conflict",
		"request_id", middleware.GetReqID(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"status", http.StatusConflict,
		"error", err,
	)

	if writeErr := writeJSONError(
		w,
		http.StatusConflict,
		err.Error(),
	); writeErr != nil {
		app.logResponseError(r, writeErr)
	}
}

// Centralized logging for response-writing failures.
func (app *application) logResponseError(
	r *http.Request,
	err error,
) {
	app.logger.Errorw("failed to write response",
		"request_id", middleware.GetReqID(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)
}
