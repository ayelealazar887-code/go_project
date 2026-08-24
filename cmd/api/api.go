package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ale/go_project/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config    config
	store     store.Storage
}

type dbConfig struct {
	addr           string
	maxOpenConns   int
	maxIdleConns   int
	maxIdleTime    string
}

type config struct {
	addr  string
	db    dbConfig
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", app.healthCheck)
	})

	return r
}

func (app *application) run(mux http.Handler) error{
    
	srv := &http.Server{
    Addr:         app.config.addr,
    Handler:      mux,
    ReadTimeout:  30 * time.Second,
    WriteTimeout: 10 * time.Second,
    IdleTimeout:  2 * time.Minute,
}
    log.Printf("server listening on %s", app.config.addr)

	return srv.ListenAndServe()
}