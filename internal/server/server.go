package server

import (
	"forum/internal/server/db"
	"forum/internal/server/handlers"
	"net/http"
)

func Start(address string) error {
	db, err := db.Create(DB_PATH)
	if err != nil {
		return err
	}
	mux := handlers.New(db)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}
	return srv.ListenAndServe()
}

const DB_PATH = "./database.db"
