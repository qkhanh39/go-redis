package command

import (
	"strconv"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleLPop(args []protocol.Value) protocol.Value {
	if len(args) != 2 && len(args) != 3 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'LPOP'",
		}
	}

	key := args[1].Bulk
	count := 1

	if len(args) == 3 {
		parsed, err := strconv.Atoi(args[2].Bulk)
		if err != nil || parsed < 0 {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: "ERR value is not an integer or out of range",
			}
		}
		count = parsed
	}

	values, err := d.store.LPop(key, count)
	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
		}
	}

	if values == nil {
		if len(args) == 2 {
			return protocol.Value{Type: protocol.NullBulkstringType}
		}
		return protocol.Value{
			Type:  protocol.ArrayType,
			Array: []protocol.Value{},
		}
	}

	if len(args) == 2 {
		return protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: values[0],
		}
	}

	respArray := make([]protocol.Value, len(values))
	for i, v := range values {
		respArray[i] = protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: v,
		}
	}

	return protocol.Value{
		Type:  protocol.ArrayType,
		Array: respArray,
	}
}
