package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleType(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'TYPE'",
		}
	}

	key := args[1].Bulk
	t := d.store.Type(key)

	return protocol.Value{
		Type: protocol.SimpleStringType,
		Bulk: t,
	}
}
