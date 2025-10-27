package main

import (
	"forum/internal/server"
	"log"
)

const address = ":8080"
const dbPath = "database.db"

func main() {
	err := server.Start(address, dbPath)
	if err != nil {
		log.Fatal(err)
	}
}
