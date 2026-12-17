package main

import (
	"go-practice-social/internal/store"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config config
	store  store.Storage
}

type config struct {
	addr string
	db   dbConfig
	env  string
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleCons  int
	maxIdleTime  string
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
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", app.healthCheckHandler)

		r.Route("/posts", func(r chi.Router) {
			r.Post("/", app.createPostHandler)

			r.Route("/{postID}", func(r chi.Router) {
				r.Get("/", app.getPostHandler)
				r.Delete("/", app.deletePostHandler)
				r.Patch("/", app.updatePostHandler)
				r.Post("/comments", app.createCommentHandler)

			})
		})

		r.Route("/users", func(r chi.Router) {

			r.Get("/feed", app.getUserFeedHandler)

			r.Route("/{userID}", func(r chi.Router) {

				r.Use(app.usersContextMiddleware)

				r.Get("/", app.getUserHandler)

				r.Put("/follow", app.followUserHandler)

				r.Put("/unfollow", app.unfollowUserHandler)
			})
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

	log.Printf("Server has started")
	return srv.ListenAndServe()
}
