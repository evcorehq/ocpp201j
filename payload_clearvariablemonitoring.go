package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ClearVariableMonitoringRequest and
// ClearVariableMonitoringResponse in OCPP 2.0.1 Part 2.
const (
	sectionClearVariableMonitoringRequest  = "Messages 1.10.1"
	sectionClearVariableMonitoringResponse = "Messages 1.10.2"
)

// clearVariableMonitoringRequestJSON is the JSON form of
// ClearVariableMonitoringRequest (Messages 1.10.1).
type clearVariableMonitoringRequestJSON struct {
	Id         []int32        `json:"id"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// clearVariableMonitoringResponseJSON is the JSON form of
// ClearVariableMonitoringResponse (Messages 1.10.2).
type clearVariableMonitoringResponseJSON struct {
	ClearMonitoringResult []clearMonitoringResultTypeJSON `json:"clearMonitoringResult"`
	CustomData            customDataJSON                  `json:"customData,omitempty"`
}

// decodeClearVariableMonitoring decodes ClearVariableMonitoringRequest and
// ClearVariableMonitoringResponse.
func decodeClearVariableMonitoring(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *clearvariablemonitoring.Request:
		return true, decodeInto(
			target,
			payload,
			sectionClearVariableMonitoringRequest,
			readClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		)
	case *clearvariablemonitoring.Response:
		return true, decodeInto(
			target,
			payload,
			sectionClearVariableMonitoringResponse,
			readClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		)
	default:
		return false, nil
	}
}

// readClearVariableMonitoringRequest reads the fields of
// ClearVariableMonitoringRequest.
func readClearVariableMonitoringRequest(
	obj *object,
) clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         required(obj, "id", list("integer", "1..*", integer)),
		CustomData: optional(obj, "customData", customData),
	}
}

// readClearVariableMonitoringResponse reads the fields of
// ClearVariableMonitoringResponse.
func readClearVariableMonitoringResponse(
	obj *object,
) clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: required(
			obj,
			"clearMonitoringResult",
			list(
				"ClearMonitoringResultType",
				"1..*",
				class(
					"ClearMonitoringResultType",
					"Datatypes 2.15",
					readClearMonitoringResultType,
					types.NewClearMonitoringResultType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeClearVariableMonitoring encodes ClearVariableMonitoringRequest and
// ClearVariableMonitoringResponse.
func encodeClearVariableMonitoring(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearvariablemonitoring.Request:
		return encodeMessage(
			sectionClearVariableMonitoringRequest,
			fieldsClearVariableMonitoringRequest(value),
			clearvariablemonitoring.NewRequest,
			formClearVariableMonitoringRequest,
		)
	case clearvariablemonitoring.Response:
		return encodeMessage(
			sectionClearVariableMonitoringResponse,
			fieldsClearVariableMonitoringResponse(value),
			clearvariablemonitoring.NewResponse,
			formClearVariableMonitoringResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsClearVariableMonitoringRequest returns the fields of value.
func fieldsClearVariableMonitoringRequest(
	value clearvariablemonitoring.Request,
) clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         value.Id(),
		CustomData: value.CustomData(),
	}
}

// fieldsClearVariableMonitoringResponse returns the fields of value.
func fieldsClearVariableMonitoringResponse(
	value clearvariablemonitoring.Response,
) clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: value.ClearMonitoringResult(),
		CustomData:            value.CustomData(),
	}
}

// formClearVariableMonitoringRequest returns the JSON form of the fields of
// ClearVariableMonitoringRequest.
func formClearVariableMonitoringRequest(
	fields clearvariablemonitoring.RequestFields,
) clearVariableMonitoringRequestJSON {
	return clearVariableMonitoringRequestJSON{
		Id:         listOf(fields.Id, integerNumber),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formClearVariableMonitoringResponse returns the JSON form of the fields of
// ClearVariableMonitoringResponse.
func formClearVariableMonitoringResponse(
	fields clearvariablemonitoring.ResponseFields,
) clearVariableMonitoringResponseJSON {
	return clearVariableMonitoringResponseJSON{
		ClearMonitoringResult: listOf(
			fields.ClearMonitoringResult,
			encodeClearMonitoringResultType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
