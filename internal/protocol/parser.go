package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// maxBulkSize guards against malformed or hostile length headers that would
// otherwise trigger unbounded allocations.
const maxBulkSize = 512 * 1024 * 1024

// maxArraySize caps the number of elements in a single array.
const maxArraySize = 1 << 20

// Parse reads a single RESP value (simple string, error, integer, bulk string,
// or array) from the reader. It is used both to parse incoming client commands
// and to read server replies in tests. It returns an error on malformed input
// instead of panicking, so a hostile or buggy client cannot crash the server.
func Parse(reader *bufio.Reader) (Value, error) {
	prefix, err := reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch prefix {
	case '*':
		line, err := reader.ReadString('\n')
		if err != nil {
			return Value{}, err
		}
		count, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return Value{}, fmt.Errorf("invalid array length: %w", err)
		}
		if count == -1 {
			return Value{Type: NullArrayType}, nil
		}
		if count < 0 {
			return Value{}, fmt.Errorf("negative array length: %d", count)
		}
		if count > maxArraySize {
			return Value{}, fmt.Errorf("array too large: %d", count)
		}

		values := make([]Value, 0, count)
		for i := 0; i < count; i++ {
			v, err := Parse(reader)
			if err != nil {
				return Value{}, err
			}
			values = append(values, v)
		}

		return Value{Type: ArrayType, Array: values}, nil

	case '$':
		line, err := reader.ReadString('\n')
		if err != nil {
			return Value{}, err
		}
		length, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return Value{}, fmt.Errorf("invalid bulk length: %w", err)
		}
		if length == -1 {
			return Value{Type: NullBulkstringType}, nil
		}
		if length < 0 {
			return Value{}, fmt.Errorf("negative bulk length: %d", length)
		}
		if length > maxBulkSize {
			return Value{}, fmt.Errorf("bulk string too large: %d", length)
		}

		data := make([]byte, length)
		if _, err := io.ReadFull(reader, data); err != nil {
			return Value{}, err
		}
		if _, err := reader.ReadString('\n'); err != nil {
			return Value{}, err
		}

		return Value{Type: BulkStringType, Bulk: string(data)}, nil

	case '+': // simple string
		line, err := reader.ReadString('\n')
		if err != nil {
			return Value{}, err
		}
		return Value{Type: SimpleStringType, Bulk: strings.TrimRight(line, "\r\n")}, nil

	case '-': // error
		line, err := reader.ReadString('\n')
		if err != nil {
			return Value{}, err
		}
		return Value{Type: ErrorType, Bulk: strings.TrimRight(line, "\r\n")}, nil

	case ':': // integer
		line, err := reader.ReadString('\n')
		if err != nil {
			return Value{}, err
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return Value{}, fmt.Errorf("invalid integer: %w", err)
		}
		return Value{Type: IntegerType, Int: n}, nil

	default:
		return Value{}, fmt.Errorf("unknown prefix: %q", prefix)
	}
}
