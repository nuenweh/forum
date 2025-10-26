package main

import (
	"forum/internal/changedir"
	"forum/internal/server"
	"log"
)

const address = ":80"
const dbPath = "database.db"

func main() {
	err := changedir.ChangeDirProjectRoot()

	if err != nil {
		log.Fatal(err)
	}
	err = server.Start(address, dbPath)
	if err != nil {
		log.Fatal(err)
	}
}
