package main

import (
	"go-practice-social/internal/auth"
	"go-practice-social/internal/mailer"
	"go-practice-social/internal/store"
	"net/http"
	"time"

	_ "go-practice-social/docs"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
	_ "go.uber.org/zap"
)

type application struct {
	config        config
	store         store.Storage
	logger        *zap.SugaredLogger
	mailer        mailer.Client
	authenticator *auth.JWTAuthenticator
}

type config struct {
	addr      string
	db        dbConfig
	env       string
	mail      mailConfig
	basicAuth basicAuthConfig
	jwtSecret string
}

type mailConfig struct {
	apiKey    string
	fromEmail string
	fromName  string
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleCons  int
	maxIdleTime  string
}

type basicAuthConfig struct {
	username string
	password string
}

type UpdatePostPayload struct {
	Title   *string   `json:"title" validate:"omitempty,min=1,max=100"`
	Content *string   `json:"content" validate:"omitempty,min=1,max=1000"`
	Tags    *[]string `json:"tags" validate:"omitempty,max=10,dive,required,max=30"`
}

func (app *application) mount() *chi.Mux {

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(app.requestLogger)
	r.Use(middleware.Recoverer)
	// Swagger documentation
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Get("/activate", app.activationPageHandler)

	r.Route("/v1", func(r chi.Router) {
		r.With(app.basicAuthMiddleware).
			Get("/health", app.healthCheckHandler)

		r.Route("/posts", func(r chi.Router) {
			r.Use(app.jwtAuthMiddleware)
			r.Use(app.requireRole(store.RoleUserLevel))

			r.Post("/", app.createPostHandler)

			r.Route("/{postID}", func(r chi.Router) {
				r.Get("/", app.getPostHandler)
				r.Delete("/", app.deletePostHandler)
				r.Patch("/", app.updatePostHandler)
				r.Post("/comments", app.createCommentHandler)
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Use(app.jwtAuthMiddleware)
			r.Use(app.requireRole(store.RoleUserLevel))

			r.Get("/me", app.getMeHandler)

			r.Route("/{userID}", func(r chi.Router) {
				r.Use(app.usersContextMiddleware)

				r.Get("/", app.getUserHandler)
				r.Get("/feed", app.getUserFeedHandler)
				r.Put("/follow", app.followUserHandler)
				r.Put("/unfollow", app.unfollowUserHandler)
			})
		})

		r.Route("/auth", func(r chi.Router) {

			r.Post("/register", app.registerUserHandler)

			r.Post("/activate", app.activateUserHandler)

			r.Post("/login", app.loginUserHandler)
		})

	})
	return r
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	app.logger.Infow("server started",
		"addr", app.config.addr,
		"env", app.config.env,
	)

	return srv.ListenAndServe()
}
