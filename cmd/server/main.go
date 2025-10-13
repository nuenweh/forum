package main

import (
	"forum/internal/server"
	"log"
)

const address = ":80"

func main() {
	log.SetFlags(0)
	log.Println("Starting server at", address)
	err := server.Start(address)
	if err != nil {
		log.Fatal(err)
	}
}
