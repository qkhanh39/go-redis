package main

import (
	"flag"
	"log"

	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/server"
)

func main() {
	dir := flag.String("dir", "/tmp", "RDB directory")
	dbfilename := flag.String("dbfilename", "dump.rdb", "RDB file name")
	flag.Parse()

	cfg := config.Config{
		Dir:        *dir,
		DBFilename: *dbfilename,
	}

	s := server.New("localhost:6380", &cfg)

	if err := s.Start(); err != nil {
		log.Fatal(err)
	}
}
