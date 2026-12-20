package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"go-practice-social/internal/store"
	"net/http"
	"strings"
)

type authenticatedUserKey struct{}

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

func getAuthenticatedUser(
	ctx context.Context,
) (*store.User, bool) {

	user, ok := ctx.Value(
		authenticatedUserKey{},
	).(*store.User)

	return user, ok && user != nil
}

func (app *application) jwtAuthMiddleware(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		// Step 1: Extract Authorization header.
		headers := r.Header.Values("Authorization")

		if len(headers) != 1 {
			writeJWTUnauthorized(w, false)
			return
		}

		parts := strings.Fields(headers[0])

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			writeJWTUnauthorized(w, false)
			return
		}

		// Step 2: Validate JWT.
		userID, err := app.authenticator.ValidateToken(
			parts[1],
		)

		if err != nil {
			writeJWTUnauthorized(w, true)
			return
		}

		// Step 3: Retrieve authenticated user.
		user, err := app.store.User.GetByID(
			r.Context(),
			userID,
		)

		if err != nil {

			if errors.Is(err, sql.ErrNoRows) {
				writeJWTUnauthorized(w, true)
				return
			}

			app.internalServerError(w, r, err)
			return
		}

		// Step 4: Verify account is active.
		if user == nil || !user.IsActive {
			writeJWTUnauthorized(w, true)
			return
		}

		// Step 5: Attach user to request context.
		ctx := context.WithValue(
			r.Context(),
			authenticatedUserKey{},
			user,
		)

		// Step 6: Continue to protected handler.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeJWTUnauthorized(
	w http.ResponseWriter,
	invalidToken bool,
) {

	challenge := `Bearer realm="go-practice-social"`

	if invalidToken {
		challenge += `, error="invalid_token"`
	}

	w.Header().Set("WWW-Authenticate", challenge)

	writeJSONError(
		w,
		http.StatusUnauthorized,
		"invalid or missing authentication token",
	)
}

func (app *application) requireRole(
	minLevel int,
) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				user, ok := getAuthenticatedUser(
					r.Context(),
				)

				if !ok || !user.IsActive {
					writeJSONError(
						w,
						http.StatusUnauthorized,
						"authentication required",
					)
					return
				}

				if !user.Role.HasAtLeast(minLevel) {
					writeJSONError(
						w,
						http.StatusForbidden,
						"insufficient permissions",
					)
					return
				}

				next.ServeHTTP(w, r)
			},
		)
	}
}
