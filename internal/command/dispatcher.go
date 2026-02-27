package command

import (
	"strings"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

type dispatcher struct {
	store *storage.Store
}

func NewDispatcher(storage *storage.Store) *dispatcher {
	return &dispatcher{store: storage}
}

func (d *dispatcher) Dispatch(val protocol.Value) protocol.Value {
	if val.Type != protocol.ArrayType || len(val.Array) == 0 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR invalid command",
		}
	}

	cmd := strings.ToUpper(val.Array[0].Bulk)

	switch cmd {
	case "PING":
		return d.HandlePing()
	case "ECHO":
		return d.HandleEcho(val.Array)
	case "SET":
		return d.HandleSet(val.Array)
	case "GET":
		return d.HandleGet(val.Array)
	case "RPUSH":
		return d.HandleRPush(val.Array)
	case "LRANGE":
		return d.HandleLRange(val.Array)
	case "LPUSH":
		return d.HandleLPush(val.Array)
	case "LLEN":
		return d.HandleLLen(val.Array)
	default:
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR unknown command",
		}
	}
}
