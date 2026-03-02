package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleXAdd(args []protocol.Value) protocol.Value {
	if len(args) < 5 || (len(args)-3)%2 != 0 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'XADD'",
		}
	}

	key := args[1].Bulk
	id := args[2].Bulk

	var fields []string

	for i := 3; i < len(args); i++ {
		fields = append(fields, args[i].Bulk)
	}

	returnedID, err := d.store.XAdd(key, id, fields)
	if err == storage.ErrWrongType {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
		}
	}

	if err != nil {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: err.Error(),
		}
	}

	return protocol.Value{
		Type: protocol.BulkStringType,
		Bulk: returnedID,
	}
}
