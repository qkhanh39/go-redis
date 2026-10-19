package storage

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrWrongType = errors.New("wrong type")

type Store struct {
	mu             sync.Mutex
	data           map[string]Entry
	blocked        map[string][]chan string
	blockedStreams map[string][]chan struct{}
}

func NewStore() *Store {
	return &Store{
		data:           make(map[string]Entry),
		blocked:        make(map[string][]chan string),
		blockedStreams: make(map[string][]chan struct{}),
	}
}

func (s *Store) Set(key, val string, expireAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = Entry{
		Type:     StringType,
		StrValue: val,
		ExpireAt: expireAt,
	}
}

func (s *Store) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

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

// SetNX sets key only if it does not already exist. Returns true if set.
func (s *Store) SetNX(key, val string, expireAt time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if v, ok := s.data[key]; ok {
		if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
			delete(s.data, key)
		} else {
			return false
		}
	}

	s.data[key] = Entry{Type: StringType, StrValue: val, ExpireAt: expireAt}
	return true
}

// SetXX sets key only if it already exists. Returns true if set.
func (s *Store) SetXX(key, val string, expireAt time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if !ok {
		return false
	}
	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return false
	}

	s.data[key] = Entry{Type: StringType, StrValue: val, ExpireAt: expireAt}
	return true
}

// Append appends val to the string at key and returns the new length.
func (s *Store) Append(key, val string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if ok {
		if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
			delete(s.data, key)
			ok = false
		} else if v.Type != StringType {
			return 0, ErrWrongType
		}
	}

	if !ok {
		v = Entry{Type: StringType}
	}
	v.StrValue += val
	s.data[key] = v
	return len(v.StrValue), nil
}

// Strlen returns the length of the string at key.
func (s *Store) Strlen(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if !ok {
		return 0, nil
	}
	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return 0, nil
	}
	if v.Type != StringType {
		return 0, ErrWrongType
	}
	return len(v.StrValue), nil
}

// IncrBy adds delta to the integer value at key and returns the new value.
// A missing key is treated as 0.
func (s *Store) IncrBy(key string, delta int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var cur int64
	v, ok := s.data[key]
	if ok {
		if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
			delete(s.data, key)
			ok = false
		} else if v.Type != StringType {
			return 0, ErrWrongType
		} else {
			n, err := strconv.ParseInt(v.StrValue, 10, 64)
			if err != nil {
				return 0, errors.New("ERR value is not an integer or out of range")
			}
			cur = n
		}
	}

	cur += delta
	s.data[key] = Entry{Type: StringType, StrValue: strconv.FormatInt(cur, 10)}
	return cur, nil
}

// Del removes the given keys and returns the number of keys removed.
func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := 0
	for _, k := range keys {
		if _, ok := s.data[k]; ok {
			delete(s.data, k)
			n++
		}
	}
	return n
}

// Exists returns the number of keys that exist and are not expired.
func (s *Store) Exists(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := 0
	for _, k := range keys {
		v, ok := s.data[k]
		if !ok {
			continue
		}
		if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
			delete(s.data, k)
			continue
		}
		n++
	}
	return n
}

// Expire sets a TTL on key. Returns true if the key exists.
func (s *Store) Expire(key string, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if !ok {
		return false
	}
	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return false
	}
	v.ExpireAt = time.Now().Add(ttl)
	s.data[key] = v
	return true
}

// TTL returns the remaining time-to-live for key. ok is false if the key does
// not exist or has no TTL.
func (s *Store) TTL(key string) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if !ok {
		return 0, false
	}
	if !v.ExpireAt.IsZero() && time.Now().After(v.ExpireAt) {
		delete(s.data, key)
		return 0, false
	}
	if v.ExpireAt.IsZero() {
		return 0, false
	}
	remaining := time.Until(v.ExpireAt)
	if remaining < 0 {
		remaining = 0
	}
	return remaining, true
}

// DeleteExpired removes all keys whose TTL has passed and returns the number
// removed. Used by the active-expiry sweep.
func (s *Store) DeleteExpired() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	n := 0
	for k, v := range s.data {
		if !v.ExpireAt.IsZero() && now.After(v.ExpireAt) {
			delete(s.data, k)
			n++
		}
	}
	return n
}

// SetList replaces the list at key (used by the RDB loader).
func (s *Store) SetList(key string, values []string, expireAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = Entry{Type: ListType, List: values, ExpireAt: expireAt}
}

// Snapshot returns a copy of all non-expired entries, safe to iterate without
// holding the store lock (used by the RDB writer).
func (s *Store) Snapshot() []EntrySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]EntrySnapshot, 0, len(s.data))
	for k, e := range s.data {
		if !e.ExpireAt.IsZero() && time.Now().After(e.ExpireAt) {
			continue
		}
		list := make([]string, len(e.List))
		copy(list, e.List)
		out = append(out, EntrySnapshot{
			Key:      k,
			Type:     e.Type,
			StrValue: e.StrValue,
			List:     list,
			ExpireAt: e.ExpireAt,
		})
	}
	return out
}

func (s *Store) RPush(key string, values ...string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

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

	entry.List = append(entry.List, values...)
	s.data[key] = entry

	waiters := s.blocked[key]
	if len(waiters) > 0 && len(entry.List) > 0 {
		ch := waiters[0]
		s.blocked[key] = waiters[1:]

		val := entry.List[0]
		entry.List = entry.List[1:]
		s.data[key] = entry

		go func() {
			ch <- val
		}()
	}

	return len(entry.List), nil
}

func (s *Store) LRange(key string, start, stop int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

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
	s.mu.Lock()
	defer s.mu.Unlock()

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

	waiters := s.blocked[key]
	if len(waiters) > 0 && len(entry.List) > 0 {
		ch := waiters[0]
		s.blocked[key] = waiters[1:]

		val := entry.List[0]
		entry.List = entry.List[1:]
		s.data[key] = entry

		go func() {
			ch <- val
		}()
	}
	return len(entry.List), nil
}

func (s *Store) LLen(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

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

func (s *Store) LPop(key string, count int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return nil, nil
	}

	if !entry.ExpireAt.IsZero() && time.Now().After(entry.ExpireAt) {
		delete(s.data, key)
		return nil, nil
	}

	if entry.Type != ListType {
		return nil, ErrWrongType
	}

	if len(entry.List) == 0 {
		return nil, nil
	}

	if count <= 0 {
		return nil, nil
	}

	if count > len(entry.List) {
		count = len(entry.List)
	}

	removed := entry.List[:count]
	entry.List = entry.List[count:]

	if len(entry.List) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = entry
	}

	return removed, nil
}

func (s *Store) BLPop(key string, timeout time.Duration) (string, bool, error) {
	s.mu.Lock()

	entry, ok := s.data[key]
	if ok && entry.Type != ListType {
		s.mu.Unlock()
		return "", false, ErrWrongType
	}

	if ok && len(entry.List) > 0 {
		val := entry.List[0]
		entry.List = entry.List[1:]
		s.data[key] = entry
		s.mu.Unlock()
		return val, true, nil
	}

	ch := make(chan string, 1)
	s.blocked[key] = append(s.blocked[key], ch)
	s.mu.Unlock()

	if timeout == 0 {
		val := <-ch
		return val, true, nil
	}

	select {
	case val := <-ch:
		return val, true, nil
	case <-time.After(timeout):
		s.removeBlocked(key, ch)
		return "", false, nil
	}
}

func (s *Store) removeBlocked(key string, target chan string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	waiters := s.blocked[key]
	for i, ch := range waiters {
		if ch == target {
			s.blocked[key] = append(waiters[:i], waiters[i+1:]...)
			break
		}
	}
}

func (s *Store) Type(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return "none"
	}

	if !entry.ExpireAt.IsZero() && time.Now().After(entry.ExpireAt) {
		delete(s.data, key)
		return "none"
	}

	switch entry.Type {
	case StringType:
		return "string"
	case ListType:
		return "list"
	case StreamType:
		return "stream"
	default:
		return "none"
	}
}

func (s *Store) XAdd(key string, id string, fields []string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		entry = Entry{
			Type:   StreamType,
			Stream: []StreamEntry{},
		}
	}

	if id == "*" {
		now := time.Now().UnixMilli()

		var ms int64 = now
		var seq int64 = 0

		if len(entry.Stream) > 0 {
			lastEntry := entry.Stream[len(entry.Stream)-1]
			lastID, _ := parseStreamID(lastEntry.ID)

			if ms < lastID.Ms {
				ms = lastID.Ms
				seq = lastID.Seq + 1
			} else if ms == lastID.Ms {
				seq = lastID.Seq + 1
			} else {
				seq = 0
			}
		}

		id = strconv.FormatInt(ms, 10) + "-" + strconv.FormatInt(seq, 10)
	} else if strings.HasSuffix(id, "-*") {
		msStr := strings.TrimSuffix(id, "-*")
		ms, err := strconv.ParseInt(msStr, 10, 64)
		if err != nil || ms < 0 {
			return "", errors.New("ERR Invalid stream ID format")
		}

		var seq int64

		if len(entry.Stream) == 0 {
			if ms == 0 {
				seq = 1
			} else {
				seq = 0
			}
		} else {
			lastEntry := entry.Stream[len(entry.Stream)-1]
			lastID, _ := parseStreamID(lastEntry.ID)

			if ms < lastID.Ms {
				return "", errors.New(
					"ERR The ID specified in XADD is equal or smaller than the target stream top item",
				)
			}

			if ms == lastID.Ms {
				seq = lastID.Seq + 1
			} else {
				seq = 0
			}
		}

		id = strconv.FormatInt(ms, 10) + "-" + strconv.FormatInt(seq, 10)
	}

	if entry.Type != StreamType {
		return "", ErrWrongType
	}

	newID, err := parseStreamID(id)
	if err != nil {
		return "", errors.New("ERR The ID specified in XADD must be greater than 0-0")
	}

	if len(entry.Stream) > 0 {
		lastEntry := entry.Stream[len(entry.Stream)-1]
		lastID, _ := parseStreamID(lastEntry.ID)

		if !newID.GreaterThan(lastID) {
			return "", errors.New(
				"ERR The ID specified in XADD is equal or smaller than the target stream top item",
			)
		}
	} else {
		zero := StreamID{Ms: 0, Seq: 0}
		if !newID.GreaterThan(zero) {
			return "", errors.New(
				"ERR The ID specified in XADD must be greater than 0-0",
			)
		}
	}

	newEntry := StreamEntry{
		ID:     id,
		Fields: fields,
	}

	entry.Stream = append(entry.Stream, newEntry)
	s.data[key] = entry

	waiters := s.blockedStreams[key]
	if len(waiters) > 0 {
		for _, ch := range waiters {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
		delete(s.blockedStreams, key)
	}

	return id, nil
}

func (s *Store) XRange(key, start, end string) ([]StreamEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return []StreamEntry{}, nil
	}

	if entry.Type != StreamType {
		return nil, ErrWrongType
	}

	startID, err := parseRangeID(start, true)
	if err != nil {
		return nil, errors.New("ERR Invalid stream ID")
	}

	endID, err := parseRangeID(end, false)
	if err != nil {
		return nil, errors.New("ERR Invalid stream ID")
	}

	var result []StreamEntry

	for _, e := range entry.Stream {
		id, _ := parseStreamID(e.ID)

		if !id.GreaterThan(endID) && !startID.GreaterThan(id) {
			result = append(result, e)
		}
	}

	return result, nil
}

func (s *Store) XRead(key, id string) ([]StreamEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return nil, nil
	}

	if entry.Type != StreamType {
		return nil, ErrWrongType
	}

	startID, err := parseStreamID(id)
	if err != nil {
		return nil, errors.New("ERR Invalid stream ID")
	}

	var result []StreamEntry

	for _, e := range entry.Stream {
		curID, _ := parseStreamID(e.ID)

		if curID.GreaterThan(startID) {
			result = append(result, e)
		}
	}

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}

func (s *Store) XReadBlock(
	keys []string,
	ids []string,
	timeout time.Duration,
) (map[string][]StreamEntry, error) {

	result := make(map[string][]StreamEntry)
	ch := make(chan struct{}, 1)

	s.mu.Lock()

	for i := range keys {
		entry, ok := s.data[keys[i]]
		if !ok || entry.Type != StreamType {
			continue
		}

		idStr := ids[i]

		if idStr == "$" {
			if len(entry.Stream) == 0 {
				idStr = "0-0"
			} else {
				idStr = entry.Stream[len(entry.Stream)-1].ID
			}
		}

		startID, err := parseStreamID(idStr)
		if err != nil {
			s.mu.Unlock()
			return nil, err
		}

		for _, e := range entry.Stream {
			curID, _ := parseStreamID(e.ID)
			if curID.GreaterThan(startID) {
				result[keys[i]] = append(result[keys[i]], e)
			}
		}
	}

	if len(result) > 0 {
		s.mu.Unlock()
		return result, nil
	}

	for _, key := range keys {
		s.blockedStreams[key] = append(s.blockedStreams[key], ch)
	}

	s.mu.Unlock()

	if timeout == 0 {
		<-ch
	} else {
		select {
		case <-ch:
		case <-time.After(timeout):
			s.removeMultiBlocked(keys, ch)
			return nil, nil
		}
	}

	s.mu.Lock()

	result = make(map[string][]StreamEntry)

	for i := range keys {
		entry, ok := s.data[keys[i]]
		if !ok || entry.Type != StreamType {
			continue
		}

		startID, err := parseStreamID(ids[i])
		if err != nil {
			return nil, err
		}

		for _, e := range entry.Stream {
			curID, _ := parseStreamID(e.ID)
			if curID.GreaterThan(startID) {
				result[keys[i]] = append(result[keys[i]], e)
			}
		}
	}

	s.mu.Unlock()

	s.removeMultiBlocked(keys, ch)

	return result, nil
}

func (s *Store) removeMultiBlocked(keys []string, target chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, key := range keys {
		waiters := s.blockedStreams[key]
		for i, ch := range waiters {
			if ch == target {
				s.blockedStreams[key] = append(waiters[:i], waiters[i+1:]...)
				break
			}
		}
	}
}

func (s *Store) GetLastStreamID(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != StreamType || len(entry.Stream) == 0 {
		return "0-0"
	}

	return entry.Stream[len(entry.Stream)-1].ID
}

func (s *Store) GetAllKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	var keys []string
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}
