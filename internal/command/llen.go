package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleLLen(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'LLEN'",
		}
	}

	key := args[1].Bulk

	length, err := d.store.LLen(key)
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
