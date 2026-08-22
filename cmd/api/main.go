package main

import (
	"net/http"
	"time"
	"log"
)

type application struct {
	config config
}

type config struct {
	addr  string
}

func (app *application) mount() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/health", app.healthCheck)

	return mux
}

func (app *application) run(mux *http.ServeMux) error{
    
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