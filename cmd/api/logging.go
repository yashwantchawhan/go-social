package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func (app *application) requestLogger(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			start := time.Now()

			ww := middleware.NewWrapResponseWriter(
				w,
				r.ProtoMajor,
			)

			defer func() {
				status := ww.Status()

				if status == 0 {
					status = http.StatusOK
				}

				fields := []interface{}{
					"request_id", middleware.GetReqID(r.Context()),
					"method", r.Method,
					"path", r.URL.Path,
					"status", status,
					"duration_ms", float64(time.Since(start)) / float64(time.Millisecond),
					"bytes", ww.BytesWritten(),
				}

				switch {
				case status >= 500:
					app.logger.Errorw("http request", fields...)

				case status >= 400:
					app.logger.Warnw("http request", fields...)

				default:
					app.logger.Infow("http request", fields...)
				}
			}()

			next.ServeHTTP(ww, r)
		},
	)
}
