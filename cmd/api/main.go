package main

import (
	"errors"
	"log"
	"strings"

	"go-practice-social/internal/auth"
	"go-practice-social/internal/db"
	"go-practice-social/internal/env"
	"go-practice-social/internal/logger"
	"go-practice-social/internal/mailer"
	"go-practice-social/internal/store"

	_ "github.com/lib/pq"
)

const version = "0.0.1"

// @title Go Practice Social API
// @version 1.0
// @description REST API for a social networking application.
// @host localhost:3000
// @BasePath /v1
// @schemes http
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	// Step 1: Initialize application configuration.
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr: env.GetString(
				"DB_ADDR",
				"postgres://admin:adminpassword@localhost:5432/social?sslmode=disable",
			),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleCons:  env.GetInt("DB_MAX_IDLE_CONNS", 10),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env: env.GetString("ENV", "development"),
		mail: mailConfig{
			apiKey: env.GetString(
				"SENDGRID_API_KEY", "",
			),
			fromEmail: env.GetString(
				"MAIL_FROM_EMAIL", "",
			),
			fromName: env.GetString(
				"MAIL_FROM_NAME", "Go Practice Social",
			),
		},
		basicAuth: basicAuthConfig{
			username: env.GetString("BASIC_AUTH_USERNAME", ""),
			password: env.GetString("BASIC_AUTH_PASSWORD", ""),
		},
		jwtSecret: env.GetString("JWT_SECRET", ""),
	}

	if cfg.basicAuth.username == "" ||
		cfg.basicAuth.password == "" ||
		strings.Contains(cfg.basicAuth.username, ":") {

		return errors.New("invalid basic authentication configuration")
	}

	jwtAuthenticator, err := auth.NewJWTAuthenticator(
		cfg.jwtSecret,
	)

	if err != nil {
		return err
	}

	// Step 2: Initialize structured logger.
	appLogger, err := logger.New(cfg.env)

	if err != nil {
		return err
	}

	defer appLogger.Sync()

	appLogger.Infow("initializing application",
		"version", version,
		"environment", cfg.env,
	)

	// Step 3: Initialize database connection pool.
	database, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleCons,
		cfg.db.maxIdleTime,
	)

	if err != nil {
		appLogger.Errorw("failed to initialize database",
			"error", err,
		)
		return err
	}

	defer database.Close()

	appLogger.Infow("database connection pool established",
		"max_open_connections", cfg.db.maxOpenConns,
		"max_idle_connections", cfg.db.maxIdleCons,
		"max_idle_time", cfg.db.maxIdleTime,
	)

	mailClient, err := mailer.NewSendGrid(
		cfg.mail.apiKey,
		cfg.mail.fromEmail,
		cfg.mail.fromName,
		env.GetString(
			"FRONTEND_URL",
			"http://localhost:3000",
		),
	)

	if err != nil {
		appLogger.Fatalw(
			"failed to initialize mailer",
			"error", err,
		)
	}

	// Step 4: Initialize storage layer.
	storage := store.NewStorage(database)

	// Step 5: Inject application dependencies.
	app := &application{
		config:        cfg,
		store:         storage,
		logger:        appLogger,
		mailer:        mailClient,
		authenticator: jwtAuthenticator,
	}

	// Step 6: Mount API routes and middleware.
	mux := app.mount()

	// Step 7: Start HTTP server.
	return app.run(mux)
}
