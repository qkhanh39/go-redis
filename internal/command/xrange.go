package command

import (
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleXRange(args []protocol.Value) protocol.Value {
	if len(args) != 4 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'XRANGE'",
		}
	}

	key := args[1].Bulk
	start := args[2].Bulk
	end := args[3].Bulk

	entries, err := d.store.XRange(key, start, end)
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

	var outer []protocol.Value

	for _, entry := range entries {
		idVal := protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: entry.ID,
		}

		var fieldVals []protocol.Value
		for _, f := range entry.Fields {
			fieldVals = append(fieldVals, protocol.Value{
				Type: protocol.BulkStringType,
				Bulk: f,
			})
		}

		fieldsArray := protocol.Value{
			Type:  protocol.ArrayType,
			Array: fieldVals,
		}

		outer = append(outer, protocol.Value{
			Type: protocol.ArrayType,
			Array: []protocol.Value{
				idVal,
				fieldsArray,
			},
		})
	}

	return protocol.Value{
		Type:  protocol.ArrayType,
		Array: outer,
	}
}
