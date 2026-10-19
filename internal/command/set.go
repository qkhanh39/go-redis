package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/qkhanh39/redis-clone/internal/protocol"
)

func (d *dispatcher) HandleSet(args []protocol.Value) protocol.Value {
	if len(args) < 3 {
		return wrongNumArgs("SET")
	}

	key := args[1].Bulk
	val := args[2].Bulk

	var (
		nx, xx   bool
		expireAt time.Time
	)

	for i := 3; i < len(args); i++ {
		opt := strings.ToUpper(args[i].Bulk)
		switch opt {
		case "NX":
			nx = true
		case "XX":
			xx = true
		case "EX":
			if i+1 >= len(args) {
				return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR syntax error"}
			}
			sec, err := strconv.Atoi(args[i+1].Bulk)
			if err != nil || sec <= 0 {
				return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR invalid expire time in 'SET' command"}
			}
			expireAt = time.Now().Add(time.Duration(sec) * time.Second)
			i++
		case "PX":
			if i+1 >= len(args) {
				return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR syntax error"}
			}
			ms, err := strconv.Atoi(args[i+1].Bulk)
			if err != nil || ms <= 0 {
				return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR invalid expire time in 'SET' command"}
			}
			expireAt = time.Now().Add(time.Duration(ms) * time.Millisecond)
			i++
		default:
			return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR syntax error"}
		}
	}

	if nx && xx {
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR NX and XX are at mutually exclusive"}
	}

	var set bool
	switch {
	case nx:
		set = d.store.SetNX(key, val, expireAt)
	case xx:
		set = d.store.SetXX(key, val, expireAt)
	default:
		d.store.Set(key, val, expireAt)
		set = true
	}

	if !set {
		return protocol.Value{Type: protocol.NullBulkstringType}
	}
	return protocol.Value{Type: protocol.SimpleStringType, Bulk: "OK"}
}
