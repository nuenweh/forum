package server

import (
	"context"
	"fmt"
	"forum/internal/server/db"
	"forum/internal/server/handlers"
	"forum/internal/server/models"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Start(address string) error {
	db, err := db.Create(DB_PATH)
	if err != nil {
		return err
	}
	defer db.Close()

	users, err := models.ScanAll[models.User](db, "")

	if err != nil {
		log.Fatal(err)
	}

	for _, u := range users {
		fmt.Printf("%#v\n", u)
	}

	mux := handlers.New(db)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}
	// shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop // wait for signal

	log.Println("\nGracefully shutting down.")

	// graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	}

	log.Println("Success!")
	return nil
}

const DB_PATH = "./database.db"
