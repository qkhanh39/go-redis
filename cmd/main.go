package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/server"
)

func main() {
	dir := flag.String("dir", "/tmp", "RDB directory")
	dbfilename := flag.String("dbfilename", "dump.rdb", "RDB file name")
	addr := flag.String("addr", "localhost", "bind address")
	port := flag.Int("port", 6379, "bind port")
	flag.Parse()

	cfg := config.Config{
		Dir:        *dir,
		DBFilename: *dbfilename,
	}

	s := server.New(fmt.Sprintf("%s:%d", *addr, *port), &cfg)

	if err := s.Start(); err != nil {
		log.Fatal(err)
	}
}
