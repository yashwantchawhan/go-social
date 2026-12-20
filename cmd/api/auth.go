package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"go-practice-social/internal/store"
	"go-practice-social/internal/token"

	"github.com/go-chi/chi/v5/middleware"
)

type RegisterUserPayload struct {
	Username string `json:"username" validate:"required,min=3,max=100" example:"yashwant"`

	Email string `json:"email" validate:"required,email,max=255" example:"user@example.com"`

	Password string `json:"password" validate:"required,min=15,max=72" example:"ExamplePassword123!"`
}

type RegisterUserResponse struct {
	Data RegistrationData `json:"data"`
}

type RegistrationData struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

type LoginUserPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,max=72"`
}

type LoginResponse struct {
	Data LoginData `json:"data"`
}

type LoginData struct {
	Token     string           `json:"token"`
	TokenType string           `json:"token_type"`
	User      RegistrationData `json:"user"`
}

// registerUserHandler godoc
// @Summary Register a new user
// @Description Creates an inactive user and an account activation invitation.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param payload body RegisterUserPayload true "Registration payload"
// @Success 201 {object} RegisterUserResponse
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/register [post]
func (app *application) registerUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "register_user",
	)

	var payload RegisterUserPayload

	// Step 1: Decode JSON.
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 2: Normalize input.
	payload.Username = strings.TrimSpace(
		payload.Username,
	)

	payload.Email = strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	// Step 3: Validate payload.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if len(payload.Password) > 72 {
		app.badRequestResponse(
			w,
			r,
			errors.New("password exceeds 72 bytes"),
		)
		return
	}

	// Step 4: Create user model.
	user := &store.User{
		Username: payload.Username,
		Email:    payload.Email,
		IsActive: false,
	}

	// Step 5: Hash password.
	if err := user.Password.Set(
		payload.Password,
	); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 6: Generate activation token.
	plainToken, err := token.Generate()

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 7: Hash activation token.
	tokenHash := token.Hash(plainToken)

	// Step 8: Create user and invitation atomically.
	err = app.store.User.CreateAndInvite(
		r.Context(),
		user,
		tokenHash,
	)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateUser):
			app.conflictResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}

		return
	}

	// Step 9: Send activation email.
	if err := app.mailer.SendActivation(
		r.Context(),
		user.Email,
		user.Username,
		plainToken,
	); err != nil {

		logger.Errorw(
			"failed to send activation email",
			"user_id", user.ID,
			"error", err,
		)

	} else {

		logger.Infow(
			"activation email accepted by provider",
			"user_id", user.ID,
		)
	}

	// Step 10: Return response.
	response := RegistrationData{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		IsActive: user.IsActive,
	}

	if err := app.jsonResponse(
		w,
		http.StatusCreated,
		response,
	); err != nil {
		logger.Errorw(
			"failed to write registration response",
			"error", err,
		)
	}
}

type ActivateUserPayload struct {
	Token string `json:"token" validate:"required,len=64,hexadecimal"`
}

// activateUserHandler godoc
// @Summary Activate a user account
// @Description Activates a user using a valid invitation token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param payload body ActivateUserPayload true "Activation token"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/activate [post]
func (app *application) activateUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	logger := app.logger.With(
		"request_id", middleware.GetReqID(r.Context()),
		"operation", "activate_user",
	)

	var payload ActivateUserPayload

	// Step 1: Decode payload.
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 2: Validate token.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 3: Hash original token.
	tokenHash := token.Hash(payload.Token)

	// Step 4: Activate account.
	err := app.store.User.Activate(
		r.Context(),
		tokenHash,
	)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrInvalidToken):
			app.badRequestResponse(w, r, err)

		default:
			app.internalServerError(w, r, err)
		}

		return
	}

	logger.Infow(
		"user account activated successfully",
	)

	w.WriteHeader(http.StatusNoContent)
}

// loginUserHandler godoc
// @Summary Login user
// @Description Authenticates a user and generates a JWT access token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param payload body LoginUserPayload true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/login [post]
func (app *application) loginUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()

	w.Header().Set("Cache-Control", "no-store")

	logger := app.logger.With(
		"request_id", middleware.GetReqID(ctx),
		"operation", "login_user",
	)

	var payload LoginUserPayload

	// Step 1: Decode request.
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Step 2: Normalize email.
	payload.Email = strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	// Step 3: Validate request.
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if len(payload.Password) > 72 {
		app.badRequestResponse(
			w,
			r,
			errors.New("password exceeds 72 bytes"),
		)
		return
	}

	// Step 4: Retrieve user from PostgreSQL.
	user, err := app.store.User.GetByEmail(
		ctx,
		payload.Email,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(
				w,
				http.StatusUnauthorized,
				"invalid email or password",
			)
			return
		}

		app.internalServerError(w, r, err)
		return
	}

	// Step 5: Verify password.
	if err := user.VerifyPassword(payload.Password); err != nil {

		if errors.Is(err, store.ErrInvalidCredentials) {
			writeJSONError(
				w,
				http.StatusUnauthorized,
				"invalid email or password",
			)
			return
		}

		app.internalServerError(w, r, err)
		return
	}

	// Step 6: Check account activation.
	if !user.IsActive {
		writeJSONError(
			w,
			http.StatusUnauthorized,
			"invalid email or password",
		)
		return
	}

	// Step 7: Generate JWT.
	accessToken, err := app.authenticator.GenerateToken(
		user.ID,
	)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Step 8: Build response.
	response := LoginData{
		Token:     accessToken,
		TokenType: "Bearer",
		User: RegistrationData{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			IsActive: user.IsActive,
		},
	}

	logger.Infow(
		"user authenticated successfully",
		"user_id", user.ID,
	)

	// Step 9: Return response.
	if err := app.jsonResponse(
		w,
		http.StatusOK,
		response,
	); err != nil {
		logger.Errorw(
			"failed to write login response",
			"error", err,
		)
	}
}

func requireAuthenticatedActor(
	w http.ResponseWriter,
	r *http.Request,
) (*store.User, bool) {

	actor, ok := getAuthenticatedUser(r.Context())

	if !ok || !actor.IsActive {
		writeJWTUnauthorized(w, false)
		return nil, false
	}

	if !actor.Role.HasAtLeast(store.RoleUserLevel) {
		writeJSONError(
			w,
			http.StatusForbidden,
			"insufficient permissions",
		)
		return nil, false
	}

	return actor, true
}
