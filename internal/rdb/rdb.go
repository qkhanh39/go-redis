package rdb

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/qkhanh39/redis-clone/internal/storage"
)

// rdbHeaderLen is the fixed "REDIS" + version prefix of an RDB file.
const rdbHeaderLen = 9

// Load reads an RDB file into the store. It returns an error if the file is
// malformed or cannot be read. A missing file is handled by the caller.
func Load(file *os.File, store *storage.Store) error {
	reader := bufio.NewReader(file)

	header := make([]byte, rdbHeaderLen)
	if _, err := io.ReadFull(reader, header); err != nil {
		return fmt.Errorf("rdb: read header: %w", err)
	}
	if string(header[:5]) != "REDIS" {
		return fmt.Errorf("rdb: bad magic %q", string(header[:5]))
	}

	var expireAt time.Time

	for {
		opcode, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				return fmt.Errorf("rdb: unexpected EOF")
			}
			return fmt.Errorf("rdb: read opcode: %w", err)
		}

		switch opcode {

		case 0xFF: // EOF marker
			return nil

		case 0xFA: // aux field
			if _, err := readString(reader); err != nil {
				return fmt.Errorf("rdb: aux key: %w", err)
			}
			if _, err := readString(reader); err != nil {
				return fmt.Errorf("rdb: aux value: %w", err)
			}

		case 0xFE: // db selector
			if _, _, err := readLength(reader); err != nil {
				return fmt.Errorf("rdb: db selector: %w", err)
			}

		case 0xFB: // resize hints
			if _, _, err := readLength(reader); err != nil {
				return fmt.Errorf("rdb: resize hash: %w", err)
			}
			if _, _, err := readLength(reader); err != nil {
				return fmt.Errorf("rdb: resize list: %w", err)
			}

		case 0xFC: // expire time in milliseconds
			var ms uint64
			if err := binary.Read(reader, binary.LittleEndian, &ms); err != nil {
				return fmt.Errorf("rdb: expire ms: %w", err)
			}
			expireAt = time.UnixMilli(int64(ms))

		case 0xFD: // expire time in seconds
			var sec uint32
			if err := binary.Read(reader, binary.LittleEndian, &sec); err != nil {
				return fmt.Errorf("rdb: expire sec: %w", err)
			}
			expireAt = time.Unix(int64(sec), 0)

		case 0x00: // string key/value pair
			key, err := readString(reader)
			if err != nil {
				return fmt.Errorf("rdb: key: %w", err)
			}
			value, err := readString(reader)
			if err != nil {
				return fmt.Errorf("rdb: value: %w", err)
			}
			store.Set(key, value, expireAt)
			expireAt = time.Time{}

		case 0x01: // list key/value pair
			key, err := readString(reader)
			if err != nil {
				return fmt.Errorf("rdb: list key: %w", err)
			}
			count, _, err := readLength(reader)
			if err != nil {
				return fmt.Errorf("rdb: list count: %w", err)
			}
			list := make([]string, 0, count)
			for i := 0; i < count; i++ {
				item, err := readString(reader)
				if err != nil {
					return fmt.Errorf("rdb: list item: %w", err)
				}
				list = append(list, item)
			}
			store.SetList(key, list, expireAt)
			expireAt = time.Time{}

		default:
			// Unknown opcode: stop loading rather than panic.
			return fmt.Errorf("rdb: unsupported opcode 0x%02x", opcode)
		}
	}
}

func readString(r *bufio.Reader) (string, error) {
	length, encoded, err := readLength(r)
	if err != nil {
		return "", err
	}

	if !encoded {
		buf := make([]byte, length)
		if _, err := io.ReadFull(r, buf); err != nil {
			return "", err
		}
		return string(buf), nil
	}

	switch length {
	case 0:
		val, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		return strconv.Itoa(int(int8(val))), nil

	case 1:
		var val int16
		if err := binary.Read(r, binary.LittleEndian, &val); err != nil {
			return "", err
		}
		return strconv.Itoa(int(val)), nil

	case 2:
		var val int32
		if err := binary.Read(r, binary.LittleEndian, &val); err != nil {
			return "", err
		}
		return strconv.Itoa(int(val)), nil

	default:
		return "", fmt.Errorf("rdb: unsupported string encoding %d", length)
	}
}

func readLength(r *bufio.Reader) (int, bool, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, false, err
	}

	switch b >> 6 {
	case 0:
		return int(b & 0x3F), false, nil

	case 1:
		next, err := r.ReadByte()
		if err != nil {
			return 0, false, err
		}
		length := int(b&0x3F)<<8 | int(next)
		return length, false, nil

	case 2:
		var length uint32
		if err := binary.Read(r, binary.BigEndian, &length); err != nil {
			return 0, false, err
		}
		return int(length), false, nil

	case 3:
		return int(b & 0x3F), true, nil
	}

	return 0, false, fmt.Errorf("rdb: invalid length prefix 0x%02x", b)
}
