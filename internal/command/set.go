package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/qkhanh39/redis-clone/internal/protocol"
)

func (d *dispatcher) HandleSet(args []protocol.Value) protocol.Value {
	if len(args) != 3 && len(args) != 5 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'SET'",
		}
	}

	key := args[1].Bulk
	val := args[2].Bulk

	var expireAt time.Time

	if len(args) == 5 {
		option := strings.ToUpper(args[3].Bulk)

		if option != "PX" {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: "ERR syntax error",
			}
		}

		ms, err := strconv.Atoi(args[4].Bulk)
		if err != nil || ms < 0 {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: "ERR invalid expire time",
			}
		}

		expireAt = time.Now().Add(time.Duration(ms) * time.Millisecond)
	}

	d.store.Set(key, val, expireAt)

	return protocol.Value{
		Type: protocol.SimpleStringType,
		Bulk: "OK",
	}
}
