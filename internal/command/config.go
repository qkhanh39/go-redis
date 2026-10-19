package command

import (
	"strings"

	"github.com/qkhanh39/redis-clone/internal/protocol"
)

func (d *dispatcher) HandleConfig(args []protocol.Value) protocol.Value {
	if len(args) < 3 {
		return wrongNumArgs("CONFIG")
	}

	sub := strings.ToUpper(args[1].Bulk)
	switch sub {
	case "GET":
		return d.configGet(args[2].Bulk)
	case "SET":
		if len(args) != 4 {
			return wrongNumArgs("CONFIG SET")
		}
		return d.configSet(args[2].Bulk, args[3].Bulk)
	default:
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR only CONFIG GET/SET supported"}
	}
}

func (d *dispatcher) configGet(param string) protocol.Value {
	param = strings.ToLower(param)

	var value string
	switch param {
	case "dir":
		value = d.cfg.Dir
	case "dbfilename":
		value = d.cfg.DBFilename
	default:
		return protocol.Value{Type: protocol.ArrayType, Array: []protocol.Value{}}
	}

	return protocol.Value{
		Type: protocol.ArrayType,
		Array: []protocol.Value{
			{Type: protocol.BulkStringType, Bulk: param},
			{Type: protocol.BulkStringType, Bulk: value},
		},
	}
}

func (d *dispatcher) configSet(param, value string) protocol.Value {
	param = strings.ToLower(param)

	switch param {
	case "dir":
		d.cfg.Dir = value
	case "dbfilename":
		d.cfg.DBFilename = value
	default:
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR Bad directive or wrong number of arguments"}
	}

	return protocol.Value{Type: protocol.SimpleStringType, Bulk: "OK"}
}
