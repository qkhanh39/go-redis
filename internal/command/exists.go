package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleExists(args []protocol.Value) protocol.Value {
	if len(args) < 2 {
		return wrongNumArgs("EXISTS")
	}
	keys := make([]string, 0, len(args)-1)
	for i := 1; i < len(args); i++ {
		keys = append(keys, args[i].Bulk)
	}
	return protocol.Value{Type: protocol.IntegerType, Int: d.store.Exists(keys...)}
}
