package main

import (
	"log"

	"github.com/ale/go_project/internal/env"
	"github.com/ale/go_project/internal/store"
)
func main() {

	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
	}

	store := store.NewPostgresStorage(nil)
	
	app := &application{
		config: cfg,
		store: store,
	}

	
	mux := app.mount()

	err := app.run(mux)

	if err != nil {
		log.Fatal(err)
	}

}