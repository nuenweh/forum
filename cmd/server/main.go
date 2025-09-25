package main

import (
	"fmt"
	"forum/internal/server"
	"log"
)

const ADDR = ":80"

func main() {
	log.SetFlags(0)
	fmt.Println("Starting server on port", ADDR)
	err := server.Start(ADDR)
	if err != nil {
		log.Fatal(err)
	}

}
