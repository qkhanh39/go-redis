package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleGet(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'GET'",
		}
	}

	key := args[1].Bulk

	val, ok := d.store.Get(key)
	if !ok {
		return protocol.Value{
			Type: protocol.NullBulkstringType,
		}
	}

	return protocol.Value{
		Type: protocol.BulkStringType,
		Bulk: val,
	}
}
