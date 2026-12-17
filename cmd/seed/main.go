package main

import (
	"log"

	"go-practice-social/internal/db"
	"go-practice-social/internal/env"
	"go-practice-social/internal/store"
)

func main() {

	addr := env.GetString("DB_ADDR", "")

	if addr == "" {
		log.Fatal("DB_ADDR is required")
	}

	conn, err := db.New(
		addr,
		30,
		30,
		"15m",
	)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	storage := store.NewStorage(conn)

	if err := db.Seed(storage); err != nil {
		log.Fatal(err)
	}

	log.Println("Database seeding completed successfully")
}
