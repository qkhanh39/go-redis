package server

import (
	"bufio"
	"net"
	"os"
	"path/filepath"

	"github.com/qkhanh39/redis-clone/internal/command"
	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/rdb"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

type Server struct {
	addr  string
	store *storage.Store
	cfg   *config.Config
}

func New(addr string, cfg *config.Config) *Server {
	return &Server{
		addr:  addr,
		store: storage.NewStore(),
		cfg:   cfg,
	}
}

func (s *Server) Start() error {
	s.loadRDB()

	l, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	dispatcher := command.NewDispatcher(s.store, s.cfg)

	for {
		val, err := protocol.Parse(reader)
		if err != nil {
			return
		}

		response := dispatcher.Dispatch(val)
		conn.Write(response.Encode())
	}
}

func (s *Server) loadRDB() {
	path := filepath.Join(s.cfg.Dir, s.cfg.DBFilename)

	file, err := os.Open(path)
	if err != nil {
		return // file not exist → empty DB
	}
	defer file.Close()

	rdb.Load(file, s.store)
}
