package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getreport"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetReportRequest and GetReportResponse in OCPP 2.0.1 Part 2.
const (
	sectionGetReportRequest  = "Messages 1.26.1"
	sectionGetReportResponse = "Messages 1.26.2"
)

// getReportRequestJSON is the JSON form of GetReportRequest (Messages 1.26.1).
type getReportRequestJSON struct {
	RequestId         int32                       `json:"requestId"`
	ComponentCriteria []string                    `json:"componentCriteria,omitempty"`
	ComponentVariable []componentVariableTypeJSON `json:"componentVariable,omitempty"`
	CustomData        customDataJSON              `json:"customData,omitempty"`
}

// getReportResponseJSON is the JSON form of GetReportResponse (Messages
// 1.26.2).
type getReportResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetReport decodes GetReportRequest and GetReportResponse.
func decodeGetReport(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *getreport.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetReportRequest,
			readGetReportRequest,
			getreport.NewRequest,
		)
	case *getreport.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetReportResponse,
			readGetReportResponse,
			getreport.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetReportRequest reads the fields of GetReportRequest.
func readGetReportRequest(obj *object) getreport.RequestFields {
	return getreport.RequestFields{
		RequestId: required(obj, "requestId", integer),
		ComponentCriteria: optionalList(
			obj,
			"componentCriteria",
			list(
				"ComponentCriterionEnumType",
				"0..4",
				fromText(
					"ComponentCriterionEnumType",
					types.ParseComponentCriterionEnumType,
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

// readGetReportResponse reads the fields of GetReportResponse.
func readGetReportResponse(obj *object) getreport.ResponseFields {
	return getreport.ResponseFields{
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

// encodeGetReport encodes GetReportRequest and GetReportResponse.
func encodeGetReport(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getreport.Request:
		return encodeMessage(
			sectionGetReportRequest,
			fieldsGetReportRequest(value),
			getreport.NewRequest,
			formGetReportRequest,
		)
	case getreport.Response:
		return encodeMessage(
			sectionGetReportResponse,
			fieldsGetReportResponse(value),
			getreport.NewResponse,
			formGetReportResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetReportRequest returns the fields of value.
func fieldsGetReportRequest(value getreport.Request) getreport.RequestFields {
	return getreport.RequestFields{
		RequestId:         value.RequestId(),
		ComponentCriteria: value.ComponentCriteria(),
		ComponentVariable: value.ComponentVariable(),
		CustomData:        value.CustomData(),
	}
}

// fieldsGetReportResponse returns the fields of value.
func fieldsGetReportResponse(
	value getreport.Response,
) getreport.ResponseFields {
	return getreport.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetReportRequest returns the JSON form of the fields of GetReportRequest.
func formGetReportRequest(fields getreport.RequestFields) getReportRequestJSON {
	return getReportRequestJSON{
		RequestId: integerNumber(fields.RequestId),
		ComponentCriteria: listOf(
			fields.ComponentCriteria,
			enum[types.ComponentCriterionEnumType],
		),
		ComponentVariable: listOf(
			fields.ComponentVariable,
			encodeComponentVariableType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetReportResponse returns the JSON form of the fields of
// GetReportResponse.
func formGetReportResponse(
	fields getreport.ResponseFields,
) getReportResponseJSON {
	return getReportResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
