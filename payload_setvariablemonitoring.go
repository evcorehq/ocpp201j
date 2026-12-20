package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setvariablemonitoring"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetVariableMonitoringRequest and SetVariableMonitoringResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionSetVariableMonitoringRequest  = "Messages 1.56.1"
	sectionSetVariableMonitoringResponse = "Messages 1.56.2"
)

// setVariableMonitoringRequestJSON is the JSON form of
// SetVariableMonitoringRequest (Messages 1.56.1).
type setVariableMonitoringRequestJSON struct {
	SetMonitoringData []setMonitoringDataTypeJSON `json:"setMonitoringData"`
	CustomData        customDataJSON              `json:"customData,omitempty"`
}

// setVariableMonitoringResponseJSON is the JSON form of
// SetVariableMonitoringResponse (Messages 1.56.2).
type setVariableMonitoringResponseJSON struct {
	SetMonitoringResult []setMonitoringResultTypeJSON `json:"setMonitoringResult"`
	CustomData          customDataJSON                `json:"customData,omitempty"`
}

// decodeSetVariableMonitoring decodes SetVariableMonitoringRequest and
// SetVariableMonitoringResponse.
func decodeSetVariableMonitoring(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setvariablemonitoring.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetVariableMonitoringRequest,
			readSetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		)
	case *setvariablemonitoring.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetVariableMonitoringResponse,
			readSetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetVariableMonitoringRequest reads the fields of
// SetVariableMonitoringRequest.
func readSetVariableMonitoringRequest(
	obj *object,
) setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: required(
			obj,
			"setMonitoringData",
			list(
				"SetMonitoringDataType",
				"1..*",
				class(
					"SetMonitoringDataType",
					"Datatypes 2.42",
					readSetMonitoringDataType,
					types.NewSetMonitoringDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetVariableMonitoringResponse reads the fields of
// SetVariableMonitoringResponse.
func readSetVariableMonitoringResponse(
	obj *object,
) setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: required(
			obj,
			"setMonitoringResult",
			list(
				"SetMonitoringResultType",
				"1..*",
				class(
					"SetMonitoringResultType",
					"Datatypes 2.43",
					readSetMonitoringResultType,
					types.NewSetMonitoringResultType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeSetVariableMonitoring encodes SetVariableMonitoringRequest and
// SetVariableMonitoringResponse.
func encodeSetVariableMonitoring(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setvariablemonitoring.Request:
		return encodeMessage(
			sectionSetVariableMonitoringRequest,
			fieldsSetVariableMonitoringRequest(value),
			setvariablemonitoring.NewRequest,
			formSetVariableMonitoringRequest,
		)
	case setvariablemonitoring.Response:
		return encodeMessage(
			sectionSetVariableMonitoringResponse,
			fieldsSetVariableMonitoringResponse(value),
			setvariablemonitoring.NewResponse,
			formSetVariableMonitoringResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetVariableMonitoringRequest returns the fields of value.
func fieldsSetVariableMonitoringRequest(
	value setvariablemonitoring.Request,
) setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: value.SetMonitoringData(),
		CustomData:        value.CustomData(),
	}
}

// fieldsSetVariableMonitoringResponse returns the fields of value.
func fieldsSetVariableMonitoringResponse(
	value setvariablemonitoring.Response,
) setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: value.SetMonitoringResult(),
		CustomData:          value.CustomData(),
	}
}

// formSetVariableMonitoringRequest returns the JSON form of the fields of
// SetVariableMonitoringRequest.
func formSetVariableMonitoringRequest(
	fields setvariablemonitoring.RequestFields,
) setVariableMonitoringRequestJSON {
	return setVariableMonitoringRequestJSON{
		SetMonitoringData: listOf(
			fields.SetMonitoringData,
			encodeSetMonitoringDataType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSetVariableMonitoringResponse returns the JSON form of the fields of
// SetVariableMonitoringResponse.
func formSetVariableMonitoringResponse(
	fields setvariablemonitoring.ResponseFields,
) setVariableMonitoringResponseJSON {
	return setVariableMonitoringResponseJSON{
		SetMonitoringResult: listOf(
			fields.SetMonitoringResult,
			encodeSetMonitoringResultType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
