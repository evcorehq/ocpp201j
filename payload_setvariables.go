package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setvariables"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetVariablesRequest and SetVariablesResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionSetVariablesRequest  = "Messages 1.57.1"
	sectionSetVariablesResponse = "Messages 1.57.2"
)

// setVariablesRequestJSON is the JSON form of SetVariablesRequest (Messages
// 1.57.1).
type setVariablesRequestJSON struct {
	SetVariableData []setVariableDataTypeJSON `json:"setVariableData"`
	CustomData      customDataJSON            `json:"customData,omitempty"`
}

// setVariablesResponseJSON is the JSON form of SetVariablesResponse (Messages
// 1.57.2).
type setVariablesResponseJSON struct {
	SetVariableResult []setVariableResultTypeJSON `json:"setVariableResult"`
	CustomData        customDataJSON              `json:"customData,omitempty"`
}

// decodeSetVariables decodes SetVariablesRequest and SetVariablesResponse.
func decodeSetVariables(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *setvariables.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetVariablesRequest,
			readSetVariablesRequest,
			setvariables.NewRequest,
		)
	case *setvariables.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetVariablesResponse,
			readSetVariablesResponse,
			setvariables.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetVariablesRequest reads the fields of SetVariablesRequest.
func readSetVariablesRequest(obj *object) setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: required(
			obj,
			"setVariableData",
			list(
				"SetVariableDataType",
				"1..*",
				class(
					"SetVariableDataType",
					"Datatypes 2.44",
					readSetVariableDataType,
					types.NewSetVariableDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetVariablesResponse reads the fields of SetVariablesResponse.
func readSetVariablesResponse(obj *object) setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: required(
			obj,
			"setVariableResult",
			list(
				"SetVariableResultType",
				"1..*",
				class(
					"SetVariableResultType",
					"Datatypes 2.45",
					readSetVariableResultType,
					types.NewSetVariableResultType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeSetVariables encodes SetVariablesRequest and SetVariablesResponse.
func encodeSetVariables(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setvariables.Request:
		return encodeMessage(
			sectionSetVariablesRequest,
			fieldsSetVariablesRequest(value),
			setvariables.NewRequest,
			formSetVariablesRequest,
		)
	case setvariables.Response:
		return encodeMessage(
			sectionSetVariablesResponse,
			fieldsSetVariablesResponse(value),
			setvariables.NewResponse,
			formSetVariablesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetVariablesRequest returns the fields of value.
func fieldsSetVariablesRequest(
	value setvariables.Request,
) setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: value.SetVariableData(),
		CustomData:      value.CustomData(),
	}
}

// fieldsSetVariablesResponse returns the fields of value.
func fieldsSetVariablesResponse(
	value setvariables.Response,
) setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: value.SetVariableResult(),
		CustomData:        value.CustomData(),
	}
}

// formSetVariablesRequest returns the JSON form of the fields of
// SetVariablesRequest.
func formSetVariablesRequest(
	fields setvariables.RequestFields,
) setVariablesRequestJSON {
	return setVariablesRequestJSON{
		SetVariableData: listOf(
			fields.SetVariableData,
			encodeSetVariableDataType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSetVariablesResponse returns the JSON form of the fields of
// SetVariablesResponse.
func formSetVariablesResponse(
	fields setvariables.ResponseFields,
) setVariablesResponseJSON {
	return setVariablesResponseJSON{
		SetVariableResult: listOf(
			fields.SetVariableResult,
			encodeSetVariableResultType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
