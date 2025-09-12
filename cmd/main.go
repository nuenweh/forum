package main

import (
	"forum/internal/db"
	"log"
)

func main() {
	log.SetFlags(0)
	err := db.Create()
	if err != nil {
		log.Fatal(err)
	}
}
