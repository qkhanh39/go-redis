package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

// wrongNumArgs builds the standard "wrong number of arguments" error reply.
func wrongNumArgs(cmd string) protocol.Value {
	return protocol.Value{
		Type: protocol.ErrorType,
		Bulk: "ERR wrong number of arguments for '" + cmd + "'",
	}
}

// wrongType builds the standard WRONGTYPE error reply.
func wrongType() protocol.Value {
	return protocol.Value{
		Type: protocol.ErrorType,
		Bulk: "WRONGTYPE Operation against a key holding the wrong kind of value",
	}
}
