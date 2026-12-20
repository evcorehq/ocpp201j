package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getvariables"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetVariablesRequest and GetVariablesResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionGetVariablesRequest  = "Messages 1.28.1"
	sectionGetVariablesResponse = "Messages 1.28.2"
)

// getVariablesRequestJSON is the JSON form of GetVariablesRequest (Messages
// 1.28.1).
type getVariablesRequestJSON struct {
	GetVariableData []getVariableDataTypeJSON `json:"getVariableData"`
	CustomData      customDataJSON            `json:"customData,omitempty"`
}

// getVariablesResponseJSON is the JSON form of GetVariablesResponse (Messages
// 1.28.2).
type getVariablesResponseJSON struct {
	GetVariableResult []getVariableResultTypeJSON `json:"getVariableResult"`
	CustomData        customDataJSON              `json:"customData,omitempty"`
}

// decodeGetVariables decodes GetVariablesRequest and GetVariablesResponse.
func decodeGetVariables(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *getvariables.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetVariablesRequest,
			readGetVariablesRequest,
			getvariables.NewRequest,
		)
	case *getvariables.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetVariablesResponse,
			readGetVariablesResponse,
			getvariables.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetVariablesRequest reads the fields of GetVariablesRequest.
func readGetVariablesRequest(obj *object) getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: required(
			obj,
			"getVariableData",
			list(
				"GetVariableDataType",
				"1..*",
				class(
					"GetVariableDataType",
					"Datatypes 2.25",
					readGetVariableDataType,
					types.NewGetVariableDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetVariablesResponse reads the fields of GetVariablesResponse.
func readGetVariablesResponse(obj *object) getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: required(
			obj,
			"getVariableResult",
			list(
				"GetVariableResultType",
				"1..*",
				class(
					"GetVariableResultType",
					"Datatypes 2.26",
					readGetVariableResultType,
					types.NewGetVariableResultType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeGetVariables encodes GetVariablesRequest and GetVariablesResponse.
func encodeGetVariables(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getvariables.Request:
		return encodeMessage(
			sectionGetVariablesRequest,
			fieldsGetVariablesRequest(value),
			getvariables.NewRequest,
			formGetVariablesRequest,
		)
	case getvariables.Response:
		return encodeMessage(
			sectionGetVariablesResponse,
			fieldsGetVariablesResponse(value),
			getvariables.NewResponse,
			formGetVariablesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetVariablesRequest returns the fields of value.
func fieldsGetVariablesRequest(
	value getvariables.Request,
) getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: value.GetVariableData(),
		CustomData:      value.CustomData(),
	}
}

// fieldsGetVariablesResponse returns the fields of value.
func fieldsGetVariablesResponse(
	value getvariables.Response,
) getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: value.GetVariableResult(),
		CustomData:        value.CustomData(),
	}
}

// formGetVariablesRequest returns the JSON form of the fields of
// GetVariablesRequest.
func formGetVariablesRequest(
	fields getvariables.RequestFields,
) getVariablesRequestJSON {
	return getVariablesRequestJSON{
		GetVariableData: listOf(
			fields.GetVariableData,
			encodeGetVariableDataType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetVariablesResponse returns the JSON form of the fields of
// GetVariablesResponse.
func formGetVariablesResponse(
	fields getvariables.ResponseFields,
) getVariablesResponseJSON {
	return getVariablesResponseJSON{
		GetVariableResult: listOf(
			fields.GetVariableResult,
			encodeGetVariableResultType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
