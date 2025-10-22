package main

import (
	"forum/internal/server"
	"log"
)

const address = ":80"
const dbPath = "database.db"

func main() {
	log.SetFlags(0)
	log.Println("Starting server at", address)
	err := server.Start(address, dbPath)
	if err != nil {
		log.Fatal(err)
	}
}
