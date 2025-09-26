package main

import (
	"forum/internal/server"
	"log"
)

const ADDR = ":80"

func main() {
	log.SetFlags(0)
	log.Println("Starting server on port", ADDR)
	err := server.Start(ADDR)
	if err != nil {
		log.Fatal(err)
	}

}
