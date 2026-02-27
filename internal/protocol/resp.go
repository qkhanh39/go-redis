package protocol

import "fmt"

type ValueType int

const (
	ArrayType ValueType = iota
	BulkStringType
	SimpleStringType
	ErrorType
	IntegerType
	NullBulkstringType
)

type Value struct {
	Type  ValueType
	Bulk  string
	Array []Value
	Int   int
}

func (v Value) Encode() []byte {
	switch v.Type {

	case SimpleStringType:
		return []byte("+" + v.Bulk + "\r\n")

	case BulkStringType:
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v.Bulk), v.Bulk))

	case ErrorType:
		return []byte("-" + v.Bulk + "\r\n")
	case NullBulkstringType:
		return []byte("$-1\r\n")
	case IntegerType:
		return []byte(fmt.Sprintf(":%d\r\n", v.Int))
	case ArrayType:
		if v.Array == nil {
			return []byte("*0\r\n")
		}

		result := fmt.Sprintf("*%d\r\n", len(v.Array))
		for _, elem := range v.Array {
			result += string(elem.Encode())
		}
		return []byte(result)
	default:
		return []byte("-ERR unknown type\r\n")
	}
}
