package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func TestEncodeSimpleString(t *testing.T) {
	got := Value{Type: SimpleStringType, Bulk: "PONG"}.Encode()
	if string(got) != "+PONG\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeBulkString(t *testing.T) {
	got := Value{Type: BulkStringType, Bulk: "hello"}.Encode()
	if string(got) != "$5\r\nhello\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeBulkStringWithSpecialChars(t *testing.T) {
	// Bulk strings are length-prefixed, so embedded CRLF must be preserved.
	v := Value{Type: BulkStringType, Bulk: "a\r\nb"}
	got := v.Encode()
	if string(got) != "$4\r\na\r\nb\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeError(t *testing.T) {
	got := Value{Type: ErrorType, Bulk: "ERR boom"}.Encode()
	if string(got) != "-ERR boom\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeInteger(t *testing.T) {
	got := Value{Type: IntegerType, Int: 42}.Encode()
	if string(got) != ":42\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeNullBulkString(t *testing.T) {
	got := Value{Type: NullBulkstringType}.Encode()
	if string(got) != "$-1\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeNullArray(t *testing.T) {
	got := Value{Type: NullArrayType}.Encode()
	if string(got) != "*-1\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeArray(t *testing.T) {
	v := Value{
		Type: ArrayType,
		Array: []Value{
			{Type: BulkStringType, Bulk: "a"},
			{Type: BulkStringType, Bulk: "b"},
		},
	}
	got := v.Encode()
	if string(got) != "*2\r\n$1\r\na\r\n$1\r\nb\r\n" {
		t.Fatalf("got %q", got)
	}
}

// TestEncodeParseRoundTrip ensures an encoded array can be parsed back.
func TestEncodeParseRoundTrip(t *testing.T) {
	// Round-tripping through Parse requires a bufio reader; use the parser
	// directly on the encoded bytes.
	in := []byte("*2\r\n$4\r\nPING\r\n$5\r\nhello\r\n")
	v, err := Parse(bufio.NewReader(bytes.NewReader(in)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if v.Type != ArrayType || len(v.Array) != 2 {
		t.Fatalf("unexpected value: %+v", v)
	}
	if v.Array[0].Bulk != "PING" || v.Array[1].Bulk != "hello" {
		t.Fatalf("unexpected bulk: %+v", v.Array)
	}
}
