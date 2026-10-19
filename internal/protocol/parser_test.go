package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func parseInput(t *testing.T, in string) (Value, error) {
	t.Helper()
	return Parse(bufio.NewReader(bytes.NewReader([]byte(in))))
}

func TestParseArray(t *testing.T) {
	v, err := parseInput(t, "*2\r\n$4\r\nPING\r\n$5\r\nhello\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != ArrayType || len(v.Array) != 2 {
		t.Fatalf("unexpected value: %+v", v)
	}
	if v.Array[0].Bulk != "PING" || v.Array[1].Bulk != "hello" {
		t.Fatalf("unexpected bulk: %+v", v.Array)
	}
}

func TestParseSimpleString(t *testing.T) {
	v, err := parseInput(t, "+PONG\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != SimpleStringType || v.Bulk != "PONG" {
		t.Fatalf("unexpected value: %+v", v)
	}
}

func TestParseError(t *testing.T) {
	v, err := parseInput(t, "-ERR boom\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != ErrorType || v.Bulk != "ERR boom" {
		t.Fatalf("unexpected value: %+v", v)
	}
}

func TestParseInteger(t *testing.T) {
	v, err := parseInput(t, ":42\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != IntegerType || v.Int != 42 {
		t.Fatalf("unexpected value: %+v", v)
	}
}

func TestParseNegativeInteger(t *testing.T) {
	v, err := parseInput(t, ":-2\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != IntegerType || v.Int != -2 {
		t.Fatalf("unexpected value: %+v", v)
	}
}

func TestParseNullArray(t *testing.T) {
	v, err := parseInput(t, "*-1\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != NullArrayType {
		t.Fatalf("expected null array, got %+v", v)
	}
}

func TestParseNullBulkString(t *testing.T) {
	v, err := parseInput(t, "$-1\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Type != NullBulkstringType {
		t.Fatalf("expected null bulk string, got %+v", v)
	}
}

func TestParseInvalidArrayLength(t *testing.T) {
	// Non-numeric length must error, not panic.
	if _, err := parseInput(t, "*abc\r\n"); err == nil {
		t.Fatal("expected error for invalid array length")
	}
}

func TestParseNegativeArrayLength(t *testing.T) {
	// A negative length other than -1 must error, not panic (this used to
	// allocate a slice with a negative capacity and crash).
	if _, err := parseInput(t, "*-5\r\n"); err == nil {
		t.Fatal("expected error for negative array length")
	}
}

func TestParseOversizedBulk(t *testing.T) {
	// A huge bulk length must error, not trigger an unbounded allocation.
	if _, err := parseInput(t, "$999999999999\r\n"); err == nil {
		t.Fatal("expected error for oversized bulk string")
	}
}

func TestParseTruncatedBulk(t *testing.T) {
	// Declared length larger than the available data must error, not return
	// zero-filled garbage.
	if _, err := parseInput(t, "$10\r\nabc\r\n"); err == nil {
		t.Fatal("expected error for truncated bulk string")
	}
}

func TestParseUnknownPrefix(t *testing.T) {
	if _, err := parseInput(t, "Xfoo\r\n"); err == nil {
		t.Fatal("expected error for unknown prefix")
	}
}
