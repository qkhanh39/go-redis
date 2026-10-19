package rdb

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/qkhanh39/redis-clone/internal/storage"
)

// Save writes the store's contents to file using the project's RDB format
// (the same format Load reads). String and list entries are persisted; stream
// entries are in-memory only and are skipped.
func Save(file *os.File, store *storage.Store) error {
	w := bufio.NewWriter(file)

	if _, err := w.WriteString("REDIS0009"); err != nil {
		return fmt.Errorf("rdb: header: %w", err)
	}

	// Select DB 0.
	if err := w.WriteByte(0xFE); err != nil {
		return fmt.Errorf("rdb: db selector: %w", err)
	}
	if err := writeLength(w, 0); err != nil {
		return fmt.Errorf("rdb: db number: %w", err)
	}

	for _, e := range store.Snapshot() {
		// Optional expire time (milliseconds).
		if !e.ExpireAt.IsZero() {
			if err := w.WriteByte(0xFC); err != nil {
				return fmt.Errorf("rdb: expire: %w", err)
			}
			var ms uint64 = uint64(e.ExpireAt.UnixMilli())
			if err := binary.Write(w, binary.LittleEndian, &ms); err != nil {
				return fmt.Errorf("rdb: expire: %w", err)
			}
		}

		switch e.Type {
		case storage.StringType:
			if err := w.WriteByte(0x00); err != nil {
				return fmt.Errorf("rdb: string opcode: %w", err)
			}
			if err := writeString(w, e.Key); err != nil {
				return fmt.Errorf("rdb: key: %w", err)
			}
			if err := writeString(w, e.StrValue); err != nil {
				return fmt.Errorf("rdb: value: %w", err)
			}

		case storage.ListType:
			if err := w.WriteByte(0x01); err != nil {
				return fmt.Errorf("rdb: list opcode: %w", err)
			}
			if err := writeString(w, e.Key); err != nil {
				return fmt.Errorf("rdb: key: %w", err)
			}
			if err := writeLength(w, len(e.List)); err != nil {
				return fmt.Errorf("rdb: list count: %w", err)
			}
			for _, item := range e.List {
				if err := writeString(w, item); err != nil {
					return fmt.Errorf("rdb: list item: %w", err)
				}
			}

		default:
			// Streams are not persisted (in-memory only).
		}
	}

	if err := w.WriteByte(0xFF); err != nil {
		return fmt.Errorf("rdb: eof: %w", err)
	}
	// 8 zero bytes: checksum disabled.
	if _, err := w.Write(make([]byte, 8)); err != nil {
		return fmt.Errorf("rdb: checksum: %w", err)
	}

	return w.Flush()
}

// writeLength encodes a length using the RDB length encoding (6/14/32-bit).
func writeLength(w io.Writer, length int) error {
	if length < 64 {
		_, err := w.Write([]byte{byte(length)})
		return err
	}
	if length < 16384 {
		_, err := w.Write([]byte{byte(length>>8) | 0x40, byte(length & 0xff)})
		return err
	}
	buf := make([]byte, 5)
	buf[0] = 0x80
	binary.BigEndian.PutUint32(buf[1:], uint32(length))
	_, err := w.Write(buf)
	return err
}

// writeString writes a length-prefixed raw string.
func writeString(w io.Writer, s string) error {
	if err := writeLength(w, len(s)); err != nil {
		return err
	}
	_, err := w.Write([]byte(s))
	return err
}
