package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleKeys(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR wrong number of arguments"}
	}

	if args[1].Bulk != "*" {
		return protocol.Value{Type: protocol.ArrayType, Array: []protocol.Value{}}
	}

	keys := d.store.GetAllKeys()

	var arr []protocol.Value
	for _, k := range keys {
		arr = append(arr, protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: k,
		})
	}

	return protocol.Value{
		Type:  protocol.ArrayType,
		Array: arr,
	}
}
