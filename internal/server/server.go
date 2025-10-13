package server

import (
	"context"
	"flag"
	"forum/internal/db"
	"forum/internal/server/forum"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Start(address string) error {
	seed := flag.Bool("seed", false, "use for seeding the database")
	flag.Parse()

	database, err := db.Create(DB_PATH, *seed)
	if err != nil {
		return err
	}
	defer database.Close()

	mux := forum.New(database)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}

	if *seed {
		err = db.Seed(mux.DB)
		if err != nil {
			return err
		}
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
		log.Printf("server shutdown failed: %v\n", err)
		return err
	}

	return nil
}

const DB_PATH = "./database.db"
