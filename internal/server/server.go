package server

import (
	"forum/internal/server/db"
	"forum/internal/server/handlers"
	"net/http"
)

func Start(address string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.Home)
	mux.HandleFunc("/login", handlers.Login)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}
	err := db.Create(DB_PATH)
	if err != nil {
		return err
	}
	return srv.ListenAndServe()
}

const DB_PATH = "./database.db"
