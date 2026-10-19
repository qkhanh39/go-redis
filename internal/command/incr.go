package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleIncr(args []protocol.Value) protocol.Value {
	return d.handleIncrDecr(args, "INCR", 1)
}

func (d *dispatcher) HandleDecr(args []protocol.Value) protocol.Value {
	return d.handleIncrDecr(args, "DECR", -1)
}

func (d *dispatcher) handleIncrDecr(args []protocol.Value, name string, delta int64) protocol.Value {
	if len(args) != 2 {
		return wrongNumArgs(name)
	}
	val, err := d.store.IncrBy(args[1].Bulk, delta)
	if err == storage.ErrWrongType {
		return wrongType()
	}
	if err != nil {
		return protocol.Value{Type: protocol.ErrorType, Bulk: err.Error()}
	}
	return protocol.Value{Type: protocol.IntegerType, Int: int(val)}
}
