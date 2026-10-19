package command

import "github.com/qkhanh39/redis-clone/internal/protocol"

func (d *dispatcher) HandleKeys(args []protocol.Value) protocol.Value {
	if len(args) != 2 {
		return wrongNumArgs("KEYS")
	}

	pattern := args[1].Bulk

	arr := []protocol.Value{}
	for _, k := range d.store.GetAllKeys() {
		if globMatch(pattern, k) {
			arr = append(arr, protocol.Value{Type: protocol.BulkStringType, Bulk: k})
		}
	}

	return protocol.Value{Type: protocol.ArrayType, Array: arr}
}

// globMatch reports whether name matches pattern. '*' matches any sequence of
// characters (including '/'), and '?' matches any single character. This
// mirrors the common Redis KEYS glob semantics.
func globMatch(pattern, name string) bool {
	var match func(p, s string) bool
	match = func(p, s string) bool {
		for p != "" || s != "" {
			switch {
			case p == "":
				return s == ""
			case p[0] == '*':
				for len(p) > 0 && p[0] == '*' {
					p = p[1:]
				}
				if p == "" {
					return true
				}
				for i := 0; i <= len(s); i++ {
					if match(p, s[i:]) {
						return true
					}
				}
				return false
			case s == "":
				return false
			case p[0] == '?':
				p = p[1:]
				s = s[1:]
			default:
				if p[0] != s[0] {
					return false
				}
				p = p[1:]
				s = s[1:]
			}
		}
		return true
	}
	return match(pattern, name)
}
