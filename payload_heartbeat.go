package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/heartbeat"
)

// Sections of HeartbeatRequest and HeartbeatResponse in OCPP 2.0.1 Part 2.
const (
	sectionHeartbeatRequest  = "Messages 1.29.1"
	sectionHeartbeatResponse = "Messages 1.29.2"
)

// heartbeatRequestJSON is the JSON form of HeartbeatRequest (Messages 1.29.1).
type heartbeatRequestJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// heartbeatResponseJSON is the JSON form of HeartbeatResponse (Messages
// 1.29.2).
type heartbeatResponseJSON struct {
	CurrentTime string         `json:"currentTime"`
	CustomData  customDataJSON `json:"customData,omitempty"`
}

// decodeHeartbeat decodes HeartbeatRequest and HeartbeatResponse.
func decodeHeartbeat(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *heartbeat.Request:
		return true, decodeInto(
			target,
			payload,
			sectionHeartbeatRequest,
			readHeartbeatRequest,
			alwaysValid(heartbeat.NewRequest),
		)
	case *heartbeat.Response:
		return true, decodeInto(
			target,
			payload,
			sectionHeartbeatResponse,
			readHeartbeatResponse,
			alwaysValid(heartbeat.NewResponse),
		)
	default:
		return false, nil
	}
}

// readHeartbeatRequest reads the fields of HeartbeatRequest.
func readHeartbeatRequest(obj *object) heartbeat.RequestFields {
	return heartbeat.RequestFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// readHeartbeatResponse reads the fields of HeartbeatResponse.
func readHeartbeatResponse(obj *object) heartbeat.ResponseFields {
	return heartbeat.ResponseFields{
		CurrentTime: required(obj, "currentTime", dateTime()),
		CustomData:  optional(obj, "customData", customData),
	}
}

// encodeHeartbeat encodes HeartbeatRequest and HeartbeatResponse.
func encodeHeartbeat(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case heartbeat.Request:
		return encodeMessage(
			sectionHeartbeatRequest,
			fieldsHeartbeatRequest(value),
			alwaysValid(heartbeat.NewRequest),
			formHeartbeatRequest,
		)
	case heartbeat.Response:
		return encodeMessage(
			sectionHeartbeatResponse,
			fieldsHeartbeatResponse(value),
			alwaysValid(heartbeat.NewResponse),
			formHeartbeatResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsHeartbeatRequest returns the fields of value.
func fieldsHeartbeatRequest(value heartbeat.Request) heartbeat.RequestFields {
	return heartbeat.RequestFields{
		CustomData: value.CustomData(),
	}
}

// fieldsHeartbeatResponse returns the fields of value.
func fieldsHeartbeatResponse(
	value heartbeat.Response,
) heartbeat.ResponseFields {
	return heartbeat.ResponseFields{
		CurrentTime: value.CurrentTime(),
		CustomData:  value.CustomData(),
	}
}

// formHeartbeatRequest returns the JSON form of the fields of HeartbeatRequest.
func formHeartbeatRequest(fields heartbeat.RequestFields) heartbeatRequestJSON {
	return heartbeatRequestJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formHeartbeatResponse returns the JSON form of the fields of
// HeartbeatResponse.
func formHeartbeatResponse(
	fields heartbeat.ResponseFields,
) heartbeatResponseJSON {
	return heartbeatResponseJSON{
		CurrentTime: dateTimeText(fields.CurrentTime),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}
