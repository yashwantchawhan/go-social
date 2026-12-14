package main

import (
	"fmt"
	"go-practice-social/internal/env"
	"log"
)

func main() {
	fmt.Printf("Hello My program working fine\n")
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
	}
	app := &application{
		config: cfg,
	}

	mux := app.mount()

	log.Fatal(app.run(mux))
}
