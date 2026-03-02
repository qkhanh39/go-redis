package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/storage"
)

func (d *dispatcher) HandleXRead(args []protocol.Value) protocol.Value {
	if len(args) < 4 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'XREAD'",
		}
	}

	idx := 1
	var (
		block    time.Duration
		hasBlock bool
	)

	if strings.ToUpper(args[idx].Bulk) == "BLOCK" {
		hasBlock = true
		if len(args) < 6 {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: "ERR wrong number of arguments for 'XREAD'",
			}
		}

		ms, err := strconv.Atoi(args[idx+1].Bulk)
		if err != nil {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: "ERR invalid BLOCK timeout",
			}
		}

		block = time.Duration(ms) * time.Millisecond
		idx += 2
	}

	if idx >= len(args) || strings.ToUpper(args[idx].Bulk) != "STREAMS" {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'XREAD'",
		}
	}
	idx++

	remaining := len(args) - idx
	if remaining <= 0 || remaining%2 != 0 {
		return protocol.Value{
			Type: protocol.ErrorType,
			Bulk: "ERR wrong number of arguments for 'XREAD'",
		}
	}

	n := remaining / 2
	keys := make([]string, n)
	ids := make([]string, n)

	for i := 0; i < n; i++ {
		keys[i] = args[idx+i].Bulk
		ids[i] = args[idx+n+i].Bulk

		if ids[i] == "$" {
			ids[i] = d.store.GetLastStreamID(keys[i])
		}
	}

	streamResults := make(map[string][]storage.StreamEntry)

	for i := 0; i < n; i++ {
		entries, err := d.store.XRead(keys[i], ids[i])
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

		if len(entries) > 0 {
			streamResults[keys[i]] = entries
		}
	}

	if len(streamResults) == 0 && hasBlock {
		blockResults, err := d.store.XReadBlock(keys, ids, block)
		if err != nil {
			return protocol.Value{
				Type: protocol.ErrorType,
				Bulk: err.Error(),
			}
		}
		streamResults = blockResults
	}

	if len(streamResults) == 0 {
		return protocol.Value{
			Type: protocol.NullArrayType,
		}
	}

	var streams []protocol.Value

	for i := 0; i < n; i++ {
		key := keys[i]
		entries, ok := streamResults[key]
		if !ok || len(entries) == 0 {
			continue
		}

		var entryArray []protocol.Value

		for _, e := range entries {
			idVal := protocol.Value{
				Type: protocol.BulkStringType,
				Bulk: e.ID,
			}

			var fields []protocol.Value
			for _, f := range e.Fields {
				fields = append(fields, protocol.Value{
					Type: protocol.BulkStringType,
					Bulk: f,
				})
			}

			fieldsArray := protocol.Value{
				Type:  protocol.ArrayType,
				Array: fields,
			}

			entryArray = append(entryArray, protocol.Value{
				Type: protocol.ArrayType,
				Array: []protocol.Value{
					idVal,
					fieldsArray,
				},
			})
		}

		streamEntries := protocol.Value{
			Type:  protocol.ArrayType,
			Array: entryArray,
		}

		streamKey := protocol.Value{
			Type: protocol.BulkStringType,
			Bulk: key,
		}

		streams = append(streams, protocol.Value{
			Type: protocol.ArrayType,
			Array: []protocol.Value{
				streamKey,
				streamEntries,
			},
		})
	}

	return protocol.Value{
		Type:  protocol.ArrayType,
		Array: streams,
	}
}
