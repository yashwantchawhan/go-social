package main

import (
	_ "embed"
	"net/http"
)

//go:embed web/activate.html
var activationHTML []byte

func (app *application) activationPageHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set(
		"Content-Type", "text/html; charset=utf-8",
	)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")

	w.WriteHeader(http.StatusOK)

	_, _ = w.Write(activationHTML)
}
