package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

func (app *application) basicAuthMiddleware(
	next http.Handler,
) http.Handler {

	expectedUsername := app.config.basicAuth.username
	expectedPassword := app.config.basicAuth.password

	expectedUserHash := sha256.Sum256(
		[]byte(expectedUsername),
	)

	expectedPassHash := sha256.Sum256(
		[]byte(expectedPassword),
	)

	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			// Step 1: Extract credentials.

			app.logger.Infow(
				"basic authentication middleware invoked",
			)

			username, password, ok := r.BasicAuth()

			app.logger.Infow(
				"checking credentials",
				"credentials_present", ok,
			)

			// Step 2: Hash supplied credentials.
			userHash := sha256.Sum256([]byte(username))
			passHash := sha256.Sum256([]byte(password))

			// Step 3: Compare credentials.
			userMatch := subtle.ConstantTimeCompare(
				userHash[:],
				expectedUserHash[:],
			)

			passMatch := subtle.ConstantTimeCompare(
				passHash[:],
				expectedPassHash[:],
			)

			// Step 4: Reject unauthorized requests.
			if !ok ||
				expectedUsername == "" ||
				expectedPassword == "" ||
				userMatch != 1 ||
				passMatch != 1 {

				w.Header().Set(
					"WWW-Authenticate",
					`Basic realm="go-practice-social", charset="UTF-8"`,
				)

				writeJSONError(
					w,
					http.StatusUnauthorized,
					"invalid or missing credentials",
				)

				return
			}

			// Step 5: Execute the protected handler.
			next.ServeHTTP(w, r)
		},
	)
}
