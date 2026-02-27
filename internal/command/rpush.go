package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleRPush(args []protocol.Value) protocol.Value {
	if len(args) < 3 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'RPush'",
		}
	}

	key := args[1].Bulk

	values := make([]string, 0)
	for i := 2; i < len(args); i++ {
		values = append(values, args[i].Bulk)
	}

	length := d.store.RPush(key, values...)

	if length == -1 {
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
