package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleLPush(args []protocol.Value) protocol.Value {
	if len(args) < 3 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'LPUSH'",
		}
	}

	key := args[1].Bulk

	values := make([]string, 0)
	for i := 2; i < len(args); i++ {
		values = append(values, args[i].Bulk)
	}

	length, err := d.store.LPush(key, values...)

	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
		}
	}

	return protocol.Value{
		Type: protocol.IntegerType,
		Int:  length,
	}
}
