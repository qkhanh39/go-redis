package command

import (
	"strconv"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleLRange(args []protocol.Value) protocol.Value {
	if len(args) != 4 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'LRANGE'",
		}
	}

	key := args[1].Bulk

	start, err1 := strconv.Atoi(args[2].Bulk)
	stop, err2 := strconv.Atoi(args[3].Bulk)

	if err1 != nil || err2 != nil {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR value is not an integer or out of range",
		}
	}

	values, err := d.store.LRange(key, start, stop)

	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
		}
	}

	respArray := make([]protocol.Value, 0, len(values))
	for _, v := range values {
		respArray = append(respArray, protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: v,
		})
	}

	return protocol.Value{
		Type:  protocol.ArrayType,
		Array: respArray,
	}
}
