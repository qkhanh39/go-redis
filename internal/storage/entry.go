package storage

import "time"

type ValueType int

const (
	StringType ValueType = iota
	ListType
)

type Entry struct {
	Type     ValueType
	StrValue string
	List     []string
	ExpireAt time.Time
}
