package rdb

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/qkhanh39/redis-clone/internal/storage"
)

func Load(file *os.File, store *storage.Store) {
	reader := bufio.NewReader(file)

	header := make([]byte, 9)
	_, err := io.ReadFull(reader, header)
	if err != nil {
		return
	}

	var expireAt time.Time

	for {
		opcode, err := reader.ReadByte()
		if err != nil {
			return
		}

		switch opcode {

		case 0xFF:
			return

		case 0xFA:
			readString(reader)
			readString(reader)

		case 0xFE:
			readLength(reader)

		case 0xFB:
			readLength(reader)
			readLength(reader)

		case 0xFC:
			var ms uint64
			binary.Read(reader, binary.LittleEndian, &ms)
			expireAt = time.UnixMilli(int64(ms))

		case 0xFD:
			var sec uint32
			binary.Read(reader, binary.LittleEndian, &sec)
			expireAt = time.Unix(int64(sec), 0)

		case 0x00:
			key := readString(reader)
			value := readString(reader)
			store.Set(key, value, expireAt)
			expireAt = time.Time{}

		default:
		}
	}
}

func readString(r *bufio.Reader) string {
	length, encoded := readLength(r)

	if !encoded {
		buf := make([]byte, length)
		io.ReadFull(r, buf)
		return string(buf)
	}

	switch length {

	case 0:
		val, _ := r.ReadByte()
		return strconv.Itoa(int(int8(val)))

	case 1:
		var val int16
		binary.Read(r, binary.LittleEndian, &val)
		return strconv.Itoa(int(val))

	case 2:
		var val int32
		binary.Read(r, binary.LittleEndian, &val)
		return strconv.Itoa(int(val))

	default:
		panic("unsupported string encoding")
	}
}

func readLength(r *bufio.Reader) (int, bool) {
	b, _ := r.ReadByte()

	switch b >> 6 {

	case 0:
		return int(b & 0x3F), false

	case 1: 
		next, _ := r.ReadByte()
		length := int(b&0x3F)<<8 | int(next)
		return length, false

	case 2: 
		var length uint32
		binary.Read(r, binary.BigEndian, &length)
		return int(length), false

	case 3: 
		return int(b & 0x3F), true
	}

	return 0, false
}
