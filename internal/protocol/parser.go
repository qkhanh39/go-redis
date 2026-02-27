package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Parse(reader *bufio.Reader) (Value, error) {
	prefix, err := reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch prefix {
	case '*':
		line, _ := reader.ReadString('\n')
		count, _ := strconv.Atoi(strings.TrimSpace(line))

		values := make([]Value, 0, count)
		for i := 0; i < count; i++ {
			v, err := Parse(reader)
			if err != nil {
				return Value{}, err
			}

			values = append(values, v)
		}

		return Value{
			Type:  ArrayType,
			Array: values,
		}, nil
	case '$':
		line, _ := reader.ReadString('\n')
		length, _ := strconv.Atoi(strings.TrimSpace(line))

		if length < 0 {
			return Value{Type: NullBulkstringType}, nil
		}

		data := make([]byte, length)
		io.ReadFull(reader, data)
		reader.ReadString('\n')

		return Value{
			Type: BulkStringType,
			Bulk: string(data),
		}, nil
	default:
		return Value{}, fmt.Errorf("unknown prefix: %v", string(prefix))
	}
}
