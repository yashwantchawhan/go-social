package main

import (
	"fmt"
	"log"

	"go-practice-social/internal/db"
	"go-practice-social/internal/env"
	"go-practice-social/internal/store"

	_ "github.com/lib/pq"
)

const version = "0.0.1"

func main() {
	fmt.Printf("Hello My program working fine\n")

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
		env: env.GetString("ENV", "developement"),
	}

	db, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleCons, cfg.db.maxIdleTime)

	if err != nil {
		log.Panic(err)
	}

	defer db.Close()

	log.Print("Database connection pool established")

	store := store.NewStorage(db)
	app := &application{
		config: cfg,
		store:  store,
	}

	log.Printf("Server has started on %s", cfg.addr)

	mux := app.mount()

	log.Fatal(app.run(mux))
}
