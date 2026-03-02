package command

import (
	"strconv"
	"time"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleBLPop(args []protocol.Value) protocol.Value {
	if len(args) != 3 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'BLPOP'",
		}
	}

	key := args[1].Bulk

	timeoutFloat, err := strconv.ParseFloat(args[2].Bulk, 64)
	if err != nil || timeoutFloat < 0 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR timeout is not a float or out of range",
		}
	}

	timeout := time.Duration(timeoutFloat * float64(time.Second))

	val, ok, err := d.store.BLPop(key, timeout)
	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
		}
	}

	if !ok {
		return protocol.Value{
			Type: protocol.NullArrayType,
		}
	}

	return protocol.Value{
		Type: protocol.ArrayType,
		Array: []protocol.Value{
			{Type: protocol.BulkStringType, Bulk: key},
			{Type: protocol.BulkStringType, Bulk: val},
		},
	}
}
