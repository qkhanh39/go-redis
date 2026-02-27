package storage

import "time"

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
		Value:    val,
		ExpireAt: expireAt,
	}
}

func (s *Store) Get(key string) (string, bool) {
	v, ok := s.data[key]
	if !ok {
		return "", false
	}

	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return "", false
	}

	return v.Value, true
}
