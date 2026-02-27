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
		Type:     StringType,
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

func (s *Store) LRange(key string, start, stop int) ([]string, error) {
	entry, ok := s.data[key]
	if !ok {
		return []string{}, nil
	}

	if !entry.ExpireAt.IsZero() && time.Now().After(entry.ExpireAt) {
		delete(s.data, key)
		return []string{}, nil
	}

	if entry.Type != ListType {
		return nil, ErrWrongType
	}

	list := entry.List
	length := len(list)

	if length == 0 {
		return []string{}, nil
	}

	if start < 0 {
		start = length + start
	}

	if stop < 0 {
		stop = length + stop
	}

	if start < 0 {
		start = 0
	}

	if stop < 0 {
		stop = 0
	}

	if start >= length {
		return []string{}, nil
	}

	if stop >= length {
		stop = length - 1
	}

	if start > stop {
		return []string{}, nil
	}

	return list[start : stop+1], nil
}

func (s *Store) LPush(key string, values ...string) (int, error) {
	entry, ok := s.data[key]
	if !ok {
		entry = Entry{
			Type: ListType,
			List: []string{},
		}
	}

	if entry.Type != ListType {
		return 0, ErrWrongType
	}

	newList := make([]string, 0, len(values)+len(entry.List))

	for i := len(values) - 1; i >= 0; i-- {
		newList = append(newList, values[i])
	}

	newList = append(newList, entry.List...)
	entry.List = newList

	s.data[key] = entry
	return len(entry.List), nil
}

func (s *Store) LLen(key string) (int, error) {
	entry, ok := s.data[key]
	if !ok {
		return 0, nil
	}

	if !entry.ExpireAt.IsZero() && time.Now().After(entry.ExpireAt) {
		delete(s.data, key)
		return 0, nil
	}

	if entry.Type != ListType {
		return 0, ErrWrongType
	}

	return len(entry.List), nil
}
