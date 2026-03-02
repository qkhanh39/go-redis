package command

import (
	"strings"

	"github.com/qkhanh39/redis-clone/internal/config"
	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

type dispatcher struct {
	store *storage.Store
	cfg   *config.Config
}

func NewDispatcher(storage *storage.Store, cfg *config.Config) *dispatcher {
	return &dispatcher{
		store: storage,
		cfg:   cfg,
	}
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
	case "LPOP":
		return d.HandleLPop(val.Array)
	case "BLPOP":
		return d.HandleBLPop(val.Array)
	case "TYPE":
		return d.HandleType(val.Array)
	case "XADD":
		return d.HandleXAdd(val.Array)
	case "XRANGE":
		return d.HandleXRange(val.Array)
	case "XREAD":
		return d.HandleXRead(val.Array)
	case "CONFIG":
		return d.HandleConfig(val.Array)
	case "KEYS":
		return d.HandleKeys(val.Array)
	default:
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR unknown command",
		}
	}
}
