package command

import (
	"strings"

	"github.com/qkhanh39/redis-clone/internal/protocol"
)

func (d *dispatcher) HandleConfig(args []protocol.Value) protocol.Value {
	if len(args) != 3 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'CONFIG'",
		}
	}

	if strings.ToUpper(args[1].Bulk) != "GET" {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR only CONFIG GET supported",
		}
	}

	param := strings.ToLower(args[2].Bulk)

	var value string
	switch param {
	case "dir":
		value = d.cfg.Dir
	case "dbfilename":
		value = d.cfg.DBFilename
	default:
		return protocol.Value{
			Type:  protocol.ArrayType,
			Array: []protocol.Value{},
		}
	}

	return protocol.Value{
		Type: protocol.ArrayType,
		Array: []protocol.Value{
			{
				Type: protocol.BulkStringType,
				Bulk: param,
			},
			{
				Type: protocol.BulkStringType,
				Bulk: value,
			},
		},
	}
}
