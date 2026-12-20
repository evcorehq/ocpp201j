package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getmonitoringreport"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetMonitoringReportRequest and GetMonitoringReportResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetMonitoringReportRequest  = "Messages 1.25.1"
	sectionGetMonitoringReportResponse = "Messages 1.25.2"
)

// getMonitoringReportRequestJSON is the JSON form of GetMonitoringReportRequest
// (Messages 1.25.1).
type getMonitoringReportRequestJSON struct {
	RequestId          int32                       `json:"requestId"`
	MonitoringCriteria []string                    `json:"monitoringCriteria,omitempty"`
	ComponentVariable  []componentVariableTypeJSON `json:"componentVariable,omitempty"`
	CustomData         customDataJSON              `json:"customData,omitempty"`
}

// getMonitoringReportResponseJSON is the JSON form of
// GetMonitoringReportResponse (Messages 1.25.2).
type getMonitoringReportResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetMonitoringReport decodes GetMonitoringReportRequest and
// GetMonitoringReportResponse.
func decodeGetMonitoringReport(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getmonitoringreport.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetMonitoringReportRequest,
			readGetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		)
	case *getmonitoringreport.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetMonitoringReportResponse,
			readGetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetMonitoringReportRequest reads the fields of
// GetMonitoringReportRequest.
func readGetMonitoringReportRequest(
	obj *object,
) getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId: required(obj, "requestId", integer),
		MonitoringCriteria: optionalList(
			obj,
			"monitoringCriteria",
			list(
				"MonitoringCriterionEnumType",
				"0..3",
				fromText(
					"MonitoringCriterionEnumType",
					types.ParseMonitoringCriterionEnumType,
				),
			),
		),
		ComponentVariable: optionalList(
			obj,
			"componentVariable",
			list(
				"ComponentVariableType",
				"0..*",
				class(
					"ComponentVariableType",
					"Datatypes 2.17",
					readComponentVariableType,
					alwaysValid(types.NewComponentVariableType),
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetMonitoringReportResponse reads the fields of
// GetMonitoringReportResponse.
func readGetMonitoringReportResponse(
	obj *object,
) getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GenericDeviceModelStatusEnumType",
				types.ParseGenericDeviceModelStatusEnumType,
			),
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

// encodeGetMonitoringReport encodes GetMonitoringReportRequest and
// GetMonitoringReportResponse.
func encodeGetMonitoringReport(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getmonitoringreport.Request:
		return encodeMessage(
			sectionGetMonitoringReportRequest,
			fieldsGetMonitoringReportRequest(value),
			getmonitoringreport.NewRequest,
			formGetMonitoringReportRequest,
		)
	case getmonitoringreport.Response:
		return encodeMessage(
			sectionGetMonitoringReportResponse,
			fieldsGetMonitoringReportResponse(value),
			getmonitoringreport.NewResponse,
			formGetMonitoringReportResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetMonitoringReportRequest returns the fields of value.
func fieldsGetMonitoringReportRequest(
	value getmonitoringreport.Request,
) getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId:          value.RequestId(),
		MonitoringCriteria: value.MonitoringCriteria(),
		ComponentVariable:  value.ComponentVariable(),
		CustomData:         value.CustomData(),
	}
}

// fieldsGetMonitoringReportResponse returns the fields of value.
func fieldsGetMonitoringReportResponse(
	value getmonitoringreport.Response,
) getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetMonitoringReportRequest returns the JSON form of the fields of
// GetMonitoringReportRequest.
func formGetMonitoringReportRequest(
	fields getmonitoringreport.RequestFields,
) getMonitoringReportRequestJSON {
	return getMonitoringReportRequestJSON{
		RequestId: integerNumber(fields.RequestId),
		MonitoringCriteria: listOf(
			fields.MonitoringCriteria,
			enum[types.MonitoringCriterionEnumType],
		),
		ComponentVariable: listOf(
			fields.ComponentVariable,
			encodeComponentVariableType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetMonitoringReportResponse returns the JSON form of the fields of
// GetMonitoringReportResponse.
func formGetMonitoringReportResponse(
	fields getmonitoringreport.ResponseFields,
) getMonitoringReportResponseJSON {
	return getMonitoringReportResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
