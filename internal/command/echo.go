package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleEcho(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'ECHO'",
		}
	}

	return protocol.Value{
		Type: protocol.BulkStringType,
		Bulk: args[1].Bulk,
	}
}
