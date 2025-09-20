package main

import (
	"fmt"
	"forum/internal/syncmap"
)

const ADDR = ":80"

func main() {
	m := syncmap.New[string, int](5)
	m.Insert("alibi", 50)
	m.Insert("akimzhan", 100)
	m.Insert("madi", 60)
	for k, v := range m.Entries() {
		fmt.Println("key:", k, "value:", v)
	}
}
