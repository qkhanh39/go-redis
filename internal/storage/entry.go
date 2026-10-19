package storage

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

type ValueType int

const (
	StringType ValueType = iota
	ListType
	StreamType
)

type StreamID struct {
	Ms  int64
	Seq int64
}

type Entry struct {
	Type     ValueType
	StrValue string
	List     []string
	Stream   []StreamEntry
	ExpireAt time.Time
}

type StreamEntry struct {
	ID     string
	Fields []string
}

// EntrySnapshot is a copy of an entry that can be safely iterated outside the
// store lock (used by the RDB writer).
type EntrySnapshot struct {
	Key      string
	Type     ValueType
	StrValue string
	List     []string
	ExpireAt time.Time
}

func parseStreamID(id string) (StreamID, error) {
	parts := strings.Split(id, "-")
	if len(parts) != 2 {
		return StreamID{}, errors.New("invalid id format")
	}

	ms, err1 := strconv.ParseInt(parts[0], 10, 64)
	seq, err2 := strconv.ParseInt(parts[1], 10, 64)

	if err1 != nil || err2 != nil || ms < 0 || seq < 0 {
		return StreamID{}, errors.New("invalid id format")
	}

	return StreamID{Ms: ms, Seq: seq}, nil
}

func parseRangeID(id string, isStart bool) (StreamID, error) {
	if id == "-" {
		return StreamID{Ms: 0, Seq: 0}, nil
	}

	if id == "+" {
		return StreamID{Ms: math.MaxInt64, Seq: math.MaxInt64}, nil
	}

	if !strings.Contains(id, "-") {
		ms, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return StreamID{}, err
		}

		if isStart {
			return StreamID{Ms: ms, Seq: 0}, nil
		}

		return StreamID{Ms: ms, Seq: math.MaxInt64}, nil
	}

	return parseStreamID(id)
}

func (a StreamID) GreaterThan(b StreamID) bool {
	if a.Ms > b.Ms {
		return true
	}
	if a.Ms == b.Ms && a.Seq > b.Seq {
		return true
	}
	return false
}
