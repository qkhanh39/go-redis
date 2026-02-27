package main

import (
	"log"

	"github.com/qkhanh39/redis-clone/internal/server"
)

func main() {
	s := server.New("localhost:6380")

	if err := s.Start(); err != nil {
		log.Fatal(err)
	}
}
