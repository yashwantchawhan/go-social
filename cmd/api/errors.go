package main

import (
	"log"
	"net/http"
)

func (app *application) internalServerError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	log.Printf(
		"internal server error: %s path: %s error: %v",
		r.Method, r.URL.Path, err,
	)

	writeJSONError(
		w,
		http.StatusInternalServerError,
		"the server encountered a problem",
	)
}

func (app *application) badRequestResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	log.Printf(
		"bad request error: %s path: %s error: %v",
		r.Method, r.URL.Path, err,
	)

	writeJSONError(
		w,
		http.StatusBadRequest,
		err.Error(),
	)
}

func (app *application) notFoundResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	log.Printf(
		"not found error: %s path: %s error: %v",
		r.Method, r.URL.Path, err,
	)

	writeJSONError(
		w,
		http.StatusNotFound,
		"resource not found",
	)
}

func (app *application) conflictResponse(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	if writeErr := writeJSONError(
		w,
		http.StatusConflict,
		err.Error(),
	); writeErr != nil {
		log.Printf("failed to write response: %v", writeErr)
	}
}
