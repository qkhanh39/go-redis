package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandlePing() protocol.Value {
	return protocol.Value{
		Type: protocol.SimpleStringType,
		Bulk: "PONG",
	}
}
