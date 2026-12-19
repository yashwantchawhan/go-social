package main

import (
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
