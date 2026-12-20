package ocpp201j

import (
	"encoding/json"
)

// Field type boolean and its two JSON literals.
const (
	typeBoolean = "boolean"
	jsonTrue    = "true"
	jsonFalse   = "false"
)

// boolean reads a field of type boolean: the JSON literal true or false.
//
//nolint:revive // The results follow valueParser: the value, then ok.
func boolean(obj *object, path string, raw json.RawMessage) (bool, bool) {
	switch string(raw) {
	case jsonTrue:
		return true, true
	case jsonFalse:
		return false, true
	default:
		obj.dec.typeFault(path, string(raw), typeBoolean, obj.section)

		return false, false
	}
}
