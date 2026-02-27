package server

import (
	"bufio"
	"net"

	"github.com/qkhanh39/redis-clone/internal/command"
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

type Server struct {
	addr  string
	store *storage.Store
}

func New(addr string) *Server {
	return &Server{
		addr:  addr,
		store: storage.NewStore(),
	}
}

func (s *Server) Start() error {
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
	dispatcher := command.NewDispatcher(s.store)

	for {
		val, err := protocol.Parse(reader)
		if err != nil {
			return
		}

		response := dispatcher.Dispatch(val)
		conn.Write(response.Encode())
	}
}
