package server

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/protocol"
)

// startServer boots a server on a random localhost port and returns its
// bound address. The server is left running for the lifetime of the test
// process (each test binds a unique port).
func startServer(t *testing.T) net.Addr {
	t.Helper()

	cfg := &config.Config{Dir: t.TempDir(), DBFilename: "dump.rdb"}
	s := New("127.0.0.1:0", cfg)

	errCh := make(chan error, 1)
	go func() { errCh <- s.Start() }()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if a := s.BoundAddr(); a != nil {
			return a
		}
		select {
		case err := <-errCh:
			t.Fatalf("server failed to start: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Fatal("server did not start in time")
	return nil
}

func dial(t *testing.T, addr net.Addr) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", addr.String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return conn
}

// sendCommand writes a single RESP array command and reads one reply.
func sendCommand(t *testing.T, conn net.Conn, args ...string) protocol.Value {
	t.Helper()

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&buf, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write(buf.Bytes()); err != nil {
		t.Fatalf("write: %v", err)
	}

	v, err := protocol.Parse(bufio.NewReader(conn))
	if err != nil {
		t.Fatalf("parse reply: %v", err)
	}
	return v
}

func TestIntegrationPing(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	v := sendCommand(t, conn, "PING")
	if v.Type != protocol.SimpleStringType || v.Bulk != "PONG" {
		t.Fatalf("unexpected PING reply: %+v", v)
	}
}

func TestIntegrationSetGet(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	if v := sendCommand(t, conn, "SET", "k", "v"); v.Type != protocol.SimpleStringType {
		t.Fatalf("SET: %+v", v)
	}
	if v := sendCommand(t, conn, "GET", "k"); v.Type != protocol.BulkStringType || v.Bulk != "v" {
		t.Fatalf("GET: %+v", v)
	}
}

func TestIntegrationGetMissing(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	if v := sendCommand(t, conn, "GET", "nope"); v.Type != protocol.NullBulkstringType {
		t.Fatalf("expected null bulk string, got %+v", v)
	}
}

func TestIntegrationList(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	sendCommand(t, conn, "RPUSH", "l", "a", "b", "c")
	v := sendCommand(t, conn, "LRANGE", "l", "0", "-1")
	if v.Type != protocol.ArrayType || len(v.Array) != 3 {
		t.Fatalf("LRANGE: %+v", v)
	}
	if v.Array[0].Bulk != "a" || v.Array[2].Bulk != "c" {
		t.Fatalf("LRANGE values: %+v", v.Array)
	}
}

func TestIntegrationWrongType(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	sendCommand(t, conn, "RPUSH", "l", "a")
	if v := sendCommand(t, conn, "GET", "l"); v.Type != protocol.ErrorType {
		t.Fatalf("expected WRONGTYPE error, got %+v", v)
	}
}

func TestIntegrationUnknownCommand(t *testing.T) {
	conn := dial(t, startServer(t))
	defer conn.Close()

	if v := sendCommand(t, conn, "BOGUS"); v.Type != protocol.ErrorType {
		t.Fatalf("expected error for unknown command, got %+v", v)
	}
}
