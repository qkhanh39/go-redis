package protocol

import (
	"bytes"
	"strconv"
)

type ValueType int

const (
	ArrayType ValueType = iota
	BulkStringType
	SimpleStringType
	ErrorType
	IntegerType
	NullBulkstringType
	NullArrayType
)

type Value struct {
	Type  ValueType
	Bulk  string
	Array []Value
	Int   int
}

// Encode serializes the value to RESP bytes.
func (v Value) Encode() []byte {
	var buf bytes.Buffer
	encodeValue(&buf, v)
	return buf.Bytes()
}

func encodeValue(buf *bytes.Buffer, v Value) {
	switch v.Type {
	case SimpleStringType:
		buf.WriteByte('+')
		buf.WriteString(v.Bulk)
		buf.WriteString("\r\n")
	case BulkStringType:
		buf.WriteByte('$')
		buf.WriteString(strconv.Itoa(len(v.Bulk)))
		buf.WriteString("\r\n")
		buf.WriteString(v.Bulk)
		buf.WriteString("\r\n")
	case ErrorType:
		buf.WriteByte('-')
		buf.WriteString(v.Bulk)
		buf.WriteString("\r\n")
	case NullBulkstringType:
		buf.WriteString("$-1\r\n")
	case IntegerType:
		buf.WriteByte(':')
		buf.WriteString(strconv.Itoa(v.Int))
		buf.WriteString("\r\n")
	case ArrayType:
		buf.WriteByte('*')
		buf.WriteString(strconv.Itoa(len(v.Array)))
		buf.WriteString("\r\n")
		for _, elem := range v.Array {
			encodeValue(buf, elem)
		}
	case NullArrayType:
		buf.WriteString("*-1\r\n")
	default:
		buf.WriteString("-ERR unknown type\r\n")
	}
}
