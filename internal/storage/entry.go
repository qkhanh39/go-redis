package storage

import "time"

type Entry struct {
	Value    string
	ExpireAt time.Time
}
