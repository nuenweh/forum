package server

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"forum/internal/db"
	"forum/internal/models"
	"forum/internal/server/forum"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Start(address, dbPath string) error {
	seed := flag.Bool("seed", false, "use for seeding the database")
	flag.Parse()

	var (
		database *sql.DB
		err      error
	)

	_, dbFileErr := os.Stat(dbPath)

	exists := !errors.Is(dbFileErr, fs.ErrNotExist)

	*seed = *seed || !exists

	if *seed && exists {
		err = os.Remove(dbPath)
		if err != nil {
			return fmt.Errorf("couldn't drop database: %w", err)
		}
	}

	database, err = sql.Open("sqlite3", dbPath)

	if err != nil {
		return err
	}
	defer database.Close()

	if *seed {
		log.Println("Seeding the database...")
		err = db.Seed(&models.DB{DB: database})
		if err != nil {
			return err
		}
	}

	mux := forum.New(database)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}

	// shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	log.Println("Starting the server at", address)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop

	log.Println("\nGracefully shutting down.")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v\n", err)
		return err
	}
	return nil
}
