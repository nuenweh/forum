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

	user := &models.User{
		ID:       5,
		Name:     "maddie bercin",
		Email:    "top10@gmail.com",
		Password: "hellyeah",
	}

	err = models.Save(db, user)
	if err != nil {
		log.Fatal("Failed to save maddie:", err)
	}

	fmt.Println("Successfully added maddie")

	maddie := &models.User{}

	err = models.Scan(db, maddie, `name = "maddie bercin"`)
	if err != nil {
		log.Fatal("Failed to get maddie:", err)
	}
	fmt.Println("Maddie found:", maddie)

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
