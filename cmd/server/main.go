package main

import (
	"forum/internal/server"
	"log"
)

const ADDRESS = ":80"

func main() {
	log.SetFlags(0)
	log.Println("Starting server at", ADDRESS)
	err := server.Start(ADDRESS)
	if err != nil {
		log.Fatal(err)
	}
}
