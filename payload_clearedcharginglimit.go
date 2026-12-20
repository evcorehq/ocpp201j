package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/clearedcharginglimit"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ClearedChargingLimitRequest and ClearedChargingLimitResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionClearedChargingLimitRequest  = "Messages 1.9.1"
	sectionClearedChargingLimitResponse = "Messages 1.9.2"
)

// clearedChargingLimitRequestJSON is the JSON form of
// ClearedChargingLimitRequest (Messages 1.9.1).
type clearedChargingLimitRequestJSON struct {
	ChargingLimitSource string         `json:"chargingLimitSource"`
	EvseId              *int32         `json:"evseId,omitempty"`
	CustomData          customDataJSON `json:"customData,omitempty"`
}

// clearedChargingLimitResponseJSON is the JSON form of
// ClearedChargingLimitResponse (Messages 1.9.2).
type clearedChargingLimitResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeClearedChargingLimit decodes ClearedChargingLimitRequest and
// ClearedChargingLimitResponse.
func decodeClearedChargingLimit(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *clearedcharginglimit.Request:
		return true, decodeInto(
			target,
			payload,
			sectionClearedChargingLimitRequest,
			readClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		)
	case *clearedcharginglimit.Response:
		return true, decodeInto(
			target,
			payload,
			sectionClearedChargingLimitResponse,
			readClearedChargingLimitResponse,
			alwaysValid(clearedcharginglimit.NewResponse),
		)
	default:
		return false, nil
	}
}

// readClearedChargingLimitRequest reads the fields of
// ClearedChargingLimitRequest.
func readClearedChargingLimitRequest(
	obj *object,
) clearedcharginglimit.RequestFields {
	return clearedcharginglimit.RequestFields{
		ChargingLimitSource: required(
			obj,
			"chargingLimitSource",
			fromText(
				"ChargingLimitSourceEnumType",
				types.ParseChargingLimitSourceEnumType,
			),
		),
		EvseId:     optional(obj, "evseId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readClearedChargingLimitResponse reads the fields of
// ClearedChargingLimitResponse.
func readClearedChargingLimitResponse(
	obj *object,
) clearedcharginglimit.ResponseFields {
	return clearedcharginglimit.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeClearedChargingLimit encodes ClearedChargingLimitRequest and
// ClearedChargingLimitResponse.
func encodeClearedChargingLimit(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearedcharginglimit.Request:
		return encodeMessage(
			sectionClearedChargingLimitRequest,
			fieldsClearedChargingLimitRequest(value),
			clearedcharginglimit.NewRequest,
			formClearedChargingLimitRequest,
		)
	case clearedcharginglimit.Response:
		return encodeMessage(
			sectionClearedChargingLimitResponse,
			fieldsClearedChargingLimitResponse(value),
			alwaysValid(clearedcharginglimit.NewResponse),
			formClearedChargingLimitResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsClearedChargingLimitRequest returns the fields of value.
func fieldsClearedChargingLimitRequest(
	value clearedcharginglimit.Request,
) clearedcharginglimit.RequestFields {
	return clearedcharginglimit.RequestFields{
		ChargingLimitSource: value.ChargingLimitSource(),
		EvseId:              value.EvseId(),
		CustomData:          value.CustomData(),
	}
}

// fieldsClearedChargingLimitResponse returns the fields of value.
func fieldsClearedChargingLimitResponse(
	value clearedcharginglimit.Response,
) clearedcharginglimit.ResponseFields {
	return clearedcharginglimit.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formClearedChargingLimitRequest returns the JSON form of the fields of
// ClearedChargingLimitRequest.
func formClearedChargingLimitRequest(
	fields clearedcharginglimit.RequestFields,
) clearedChargingLimitRequestJSON {
	return clearedChargingLimitRequestJSON{
		ChargingLimitSource: enum(fields.ChargingLimitSource),
		EvseId:              optionalInteger(fields.EvseId),
		CustomData:          optionalCustomData(fields.CustomData),
	}
}

// formClearedChargingLimitResponse returns the JSON form of the fields of
// ClearedChargingLimitResponse.
func formClearedChargingLimitResponse(
	fields clearedcharginglimit.ResponseFields,
) clearedChargingLimitResponseJSON {
	return clearedChargingLimitResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
