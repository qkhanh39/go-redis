package storage

import (
	"errors"
	"time"
)

var ErrWrongType = errors.New("wrong type")

type Store struct {
	data map[string]Entry
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]Entry),
	}
}

func (s *Store) Set(key, val string, expireAt time.Time) {
	s.data[key] = Entry{
		StrValue: val,
		ExpireAt: expireAt,
	}
}

func (s *Store) Get(key string) (string, error) {
	v, ok := s.data[key]
	if !ok {
		return "", nil
	}

	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return "", nil
	}

	if v.Type != StringType {
		return "", ErrWrongType
	}

	return v.StrValue, nil
}

func (s *Store) RPush(key string, values ...string) int {
	entry, ok := s.data[key]

	if !ok {
		entry = Entry{
			Type: ListType,
			List: []string{},
		}
	}

	if entry.Type != ListType {
		return -1
	}

	entry.List = append(entry.List, values...)
	s.data[key] = entry

	return len(entry.List)
}
