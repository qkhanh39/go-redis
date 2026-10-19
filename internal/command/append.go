package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleAppend(args []protocol.Value) protocol.Value {
	if len(args) != 3 {
		return wrongNumArgs("APPEND")
	}
	n, err := d.store.Append(args[1].Bulk, args[2].Bulk)
	if err == storage.ErrWrongType {
		return wrongType()
	}
	return protocol.Value{Type: protocol.IntegerType, Int: n}
}

func (d *dispatcher) HandleStrlen(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return wrongNumArgs("STRLEN")
	}
	n, err := d.store.Strlen(args[1].Bulk)
	if err == storage.ErrWrongType {
		return wrongType()
	}
	return protocol.Value{Type: protocol.IntegerType, Int: n}
}
