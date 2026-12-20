package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setmonitoringlevel"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetMonitoringLevelRequest and SetMonitoringLevelResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionSetMonitoringLevelRequest  = "Messages 1.54.1"
	sectionSetMonitoringLevelResponse = "Messages 1.54.2"
)

// setMonitoringLevelRequestJSON is the JSON form of SetMonitoringLevelRequest
// (Messages 1.54.1).
type setMonitoringLevelRequestJSON struct {
	Severity   int32          `json:"severity"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// setMonitoringLevelResponseJSON is the JSON form of SetMonitoringLevelResponse
// (Messages 1.54.2).
type setMonitoringLevelResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSetMonitoringLevel decodes SetMonitoringLevelRequest and
// SetMonitoringLevelResponse.
func decodeSetMonitoringLevel(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setmonitoringlevel.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetMonitoringLevelRequest,
			readSetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		)
	case *setmonitoringlevel.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetMonitoringLevelResponse,
			readSetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetMonitoringLevelRequest reads the fields of SetMonitoringLevelRequest.
func readSetMonitoringLevelRequest(
	obj *object,
) setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   required(obj, "severity", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetMonitoringLevelResponse reads the fields of
// SetMonitoringLevelResponse.
func readSetMonitoringLevelResponse(
	obj *object,
) setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("GenericStatusEnumType", types.ParseGenericStatusEnumType),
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

// encodeSetMonitoringLevel encodes SetMonitoringLevelRequest and
// SetMonitoringLevelResponse.
func encodeSetMonitoringLevel(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setmonitoringlevel.Request:
		return encodeMessage(
			sectionSetMonitoringLevelRequest,
			fieldsSetMonitoringLevelRequest(value),
			setmonitoringlevel.NewRequest,
			formSetMonitoringLevelRequest,
		)
	case setmonitoringlevel.Response:
		return encodeMessage(
			sectionSetMonitoringLevelResponse,
			fieldsSetMonitoringLevelResponse(value),
			setmonitoringlevel.NewResponse,
			formSetMonitoringLevelResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetMonitoringLevelRequest returns the fields of value.
func fieldsSetMonitoringLevelRequest(
	value setmonitoringlevel.Request,
) setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   value.Severity(),
		CustomData: value.CustomData(),
	}
}

// fieldsSetMonitoringLevelResponse returns the fields of value.
func fieldsSetMonitoringLevelResponse(
	value setmonitoringlevel.Response,
) setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSetMonitoringLevelRequest returns the JSON form of the fields of
// SetMonitoringLevelRequest.
func formSetMonitoringLevelRequest(
	fields setmonitoringlevel.RequestFields,
) setMonitoringLevelRequestJSON {
	return setMonitoringLevelRequestJSON{
		Severity:   integerNumber(fields.Severity),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSetMonitoringLevelResponse returns the JSON form of the fields of
// SetMonitoringLevelResponse.
func formSetMonitoringLevelResponse(
	fields setmonitoringlevel.ResponseFields,
) setMonitoringLevelResponseJSON {
	return setMonitoringLevelResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
