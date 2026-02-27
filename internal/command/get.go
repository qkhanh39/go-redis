package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleGet(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'GET'",
		}
	}

	key := args[1].Bulk

	val, err := d.store.Get(key)
	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE operation against a key holding the wrong kind of value",
		}
	}

	if val == "" {
		return protocol.Value{
			Type: protocol.NullBulkstringType,
		}
	}

	return protocol.Value{
		Type: protocol.BulkStringType,
		Bulk: val,
	}
}
