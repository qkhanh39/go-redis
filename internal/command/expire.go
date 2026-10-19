package command

import (
	"strconv"
	"time"

	"github.com/qkhanh39/redis-clone/internal/protocol"
)

func (d *dispatcher) HandleExpire(args []protocol.Value) protocol.Value {
	if len(args) != 3 {
		return wrongNumArgs("EXPIRE")
	}
	sec, err := strconv.Atoi(args[2].Bulk)
	if err != nil || sec < 0 {
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR invalid expire time in 'EXPIRE' command"}
	}
	if d.store.Expire(args[1].Bulk, time.Duration(sec)*time.Second) {
		return protocol.Value{Type: protocol.IntegerType, Int: 1}
	}
	return protocol.Value{Type: protocol.IntegerType, Int: 0}
}

func (d *dispatcher) HandleTTL(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return wrongNumArgs("TTL")
	}
	key := args[1].Bulk

	if d.store.Exists(key) == 0 {
		return protocol.Value{Type: protocol.IntegerType, Int: -2}
	}

	remaining, hasTTL := d.store.TTL(key)
	if !hasTTL {
		return protocol.Value{Type: protocol.IntegerType, Int: -1}
	}

	sec := int(remaining.Seconds())
	if sec < 1 {
		sec = 1
	}
	return protocol.Value{Type: protocol.IntegerType, Int: sec}
}
