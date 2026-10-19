package server

import (
	"bufio"
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/qkhanh39/redis-clone/internal/command"
	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/rdb"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

// shutdownTimeout bounds how long Start waits for in-flight connections to
// finish after a shutdown signal. Connections blocked on BLPOP/XREAD BLOCK
// with a long or zero timeout may not drain in time and are abandoned.
const shutdownTimeout = 5 * time.Second

// expirySweepInterval is how often the active-expiry goroutine scans for
// expired keys.
const expirySweepInterval = 1 * time.Second

type Server struct {
	addr  string
	store *storage.Store
	cfg   *config.Config

	mu        sync.Mutex
	boundAddr net.Addr
}

func New(addr string, cfg *config.Config) *Server {
	return &Server{
		addr:  addr,
		store: storage.NewStore(),
		cfg:   cfg,
	}
}

// BoundAddr returns the address the server is listening on, or nil before the
// listener is established. Useful for tests that bind to a random port.
func (s *Server) BoundAddr() net.Addr {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.boundAddr
}

// Start loads any persisted RDB file, listens for connections, and serves
// them until a shutdown signal (SIGINT/SIGTERM) or a fatal listener error.
// It blocks until shutdown completes.
func (s *Server) Start() error {
	if err := s.loadRDB(); err != nil {
		log.Printf("warning: failed to load RDB: %v", err)
	}

	l, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.boundAddr = l.Addr()
	s.mu.Unlock()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Active expiry: periodically remove keys whose TTL has passed.
	sweepCtx, cancelSweep := context.WithCancel(ctx)
	defer cancelSweep()
	go func() {
		ticker := time.NewTicker(expirySweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-sweepCtx.Done():
				return
			case <-ticker.C:
				s.store.DeleteExpired()
			}
		}
	}()

	// Close the listener when the context is cancelled so Accept unblocks.
	go func() {
		<-ctx.Done()
		l.Close()
	}()

	var wg sync.WaitGroup

	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break // shutting down
			}
			return err
		}

		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			s.handleConnection(ctx, c)
		}(conn)
	}

	// Wait for in-flight connections to finish, bounded so that connections
	// stuck in a blocking command cannot hang shutdown indefinitely.
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(shutdownTimeout):
		log.Printf("warning: connections still active after %s, abandoning", shutdownTimeout)
	}

	return nil
}

func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	dispatcher := command.NewDispatcher(s.store, s.cfg)

	for {
		val, err := protocol.Parse(reader)
		if err != nil {
			return
		}

		response := dispatcher.Dispatch(val)
		if _, err := writer.Write(response.Encode()); err != nil {
			return
		}
		if err := writer.Flush(); err != nil {
			return
		}

		select {
		case <-ctx.Done():
			return
		default:
		}
	}
}

func (s *Server) loadRDB() error {
	path := filepath.Join(s.cfg.Dir, s.cfg.DBFilename)

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // no RDB file → start with an empty DB
		}
		return err
	}
	defer file.Close()

	return rdb.Load(file, s.store)
}
