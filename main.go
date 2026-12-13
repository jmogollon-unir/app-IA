package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	db, err := OpenDB(ctx, "tasks.db")
	if err != nil {
		return err
	}
	defer db.Close()

	if err := SeedTasksFromJSON(ctx, db, "data/tasks.json"); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":8080",
		Handler:           newServerHandler(db),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Servidor disponible en http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func newServerHandler(db *sql.DB) http.Handler {
	appHandler := NewHandler(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	mux.Handle("/api/v1/", appHandler)
	mux.Handle("/app", appHandler)
	mux.Handle("/app/", appHandler)
	return mux
}
