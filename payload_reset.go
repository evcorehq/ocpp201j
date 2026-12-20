package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/reset"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ResetRequest and ResetResponse in OCPP 2.0.1 Part 2.
const (
	sectionResetRequest  = "Messages 1.48.1"
	sectionResetResponse = "Messages 1.48.2"
)

// resetRequestJSON is the JSON form of ResetRequest (Messages 1.48.1).
type resetRequestJSON struct {
	Type       string         `json:"type"`
	EvseId     *int32         `json:"evseId,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// resetResponseJSON is the JSON form of ResetResponse (Messages 1.48.2).
type resetResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeReset decodes ResetRequest and ResetResponse.
func decodeReset(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *reset.Request:
		return true, decodeInto(
			target,
			payload,
			sectionResetRequest,
			readResetRequest,
			reset.NewRequest,
		)
	case *reset.Response:
		return true, decodeInto(
			target,
			payload,
			sectionResetResponse,
			readResetResponse,
			reset.NewResponse,
		)
	default:
		return false, nil
	}
}

// readResetRequest reads the fields of ResetRequest.
func readResetRequest(obj *object) reset.RequestFields {
	return reset.RequestFields{
		Type: required(
			obj,
			"type",
			fromText("ResetEnumType", types.ParseResetEnumType),
		),
		EvseId:     optional(obj, "evseId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readResetResponse reads the fields of ResetResponse.
func readResetResponse(obj *object) reset.ResponseFields {
	return reset.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("ResetStatusEnumType", types.ParseResetStatusEnumType),
		),
		StatusInfo: optional(
			obj,
			"statusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeReset encodes ResetRequest and ResetResponse.
func encodeReset(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reset.Request:
		return encodeMessage(
			sectionResetRequest,
			fieldsResetRequest(value),
			reset.NewRequest,
			formResetRequest,
		)
	case reset.Response:
		return encodeMessage(
			sectionResetResponse,
			fieldsResetResponse(value),
			reset.NewResponse,
			formResetResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsResetRequest returns the fields of value.
func fieldsResetRequest(value reset.Request) reset.RequestFields {
	return reset.RequestFields{
		Type:       value.Type(),
		EvseId:     value.EvseId(),
		CustomData: value.CustomData(),
	}
}

// fieldsResetResponse returns the fields of value.
func fieldsResetResponse(value reset.Response) reset.ResponseFields {
	return reset.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formResetRequest returns the JSON form of the fields of ResetRequest.
func formResetRequest(fields reset.RequestFields) resetRequestJSON {
	return resetRequestJSON{
		Type:       enum(fields.Type),
		EvseId:     optionalInteger(fields.EvseId),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formResetResponse returns the JSON form of the fields of ResetResponse.
func formResetResponse(fields reset.ResponseFields) resetResponseJSON {
	return resetResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
