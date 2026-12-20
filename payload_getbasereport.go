package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getbasereport"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetBaseReportRequest and GetBaseReportResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionGetBaseReportRequest  = "Messages 1.17.1"
	sectionGetBaseReportResponse = "Messages 1.17.2"
)

// getBaseReportRequestJSON is the JSON form of GetBaseReportRequest (Messages
// 1.17.1).
type getBaseReportRequestJSON struct {
	RequestId  int32          `json:"requestId"`
	ReportBase string         `json:"reportBase"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// getBaseReportResponseJSON is the JSON form of GetBaseReportResponse (Messages
// 1.17.2).
type getBaseReportResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetBaseReport decodes GetBaseReportRequest and GetBaseReportResponse.
func decodeGetBaseReport(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *getbasereport.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetBaseReportRequest,
			readGetBaseReportRequest,
			getbasereport.NewRequest,
		)
	case *getbasereport.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetBaseReportResponse,
			readGetBaseReportResponse,
			getbasereport.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetBaseReportRequest reads the fields of GetBaseReportRequest.
func readGetBaseReportRequest(obj *object) getbasereport.RequestFields {
	return getbasereport.RequestFields{
		RequestId: required(obj, "requestId", integer),
		ReportBase: required(
			obj,
			"reportBase",
			fromText("ReportBaseEnumType", types.ParseReportBaseEnumType),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetBaseReportResponse reads the fields of GetBaseReportResponse.
func readGetBaseReportResponse(obj *object) getbasereport.ResponseFields {
	return getbasereport.ResponseFields{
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

// encodeGetBaseReport encodes GetBaseReportRequest and GetBaseReportResponse.
func encodeGetBaseReport(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getbasereport.Request:
		return encodeMessage(
			sectionGetBaseReportRequest,
			fieldsGetBaseReportRequest(value),
			getbasereport.NewRequest,
			formGetBaseReportRequest,
		)
	case getbasereport.Response:
		return encodeMessage(
			sectionGetBaseReportResponse,
			fieldsGetBaseReportResponse(value),
			getbasereport.NewResponse,
			formGetBaseReportResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetBaseReportRequest returns the fields of value.
func fieldsGetBaseReportRequest(
	value getbasereport.Request,
) getbasereport.RequestFields {
	return getbasereport.RequestFields{
		RequestId:  value.RequestId(),
		ReportBase: value.ReportBase(),
		CustomData: value.CustomData(),
	}
}

// fieldsGetBaseReportResponse returns the fields of value.
func fieldsGetBaseReportResponse(
	value getbasereport.Response,
) getbasereport.ResponseFields {
	return getbasereport.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetBaseReportRequest returns the JSON form of the fields of
// GetBaseReportRequest.
func formGetBaseReportRequest(
	fields getbasereport.RequestFields,
) getBaseReportRequestJSON {
	return getBaseReportRequestJSON{
		RequestId:  integerNumber(fields.RequestId),
		ReportBase: enum(fields.ReportBase),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetBaseReportResponse returns the JSON form of the fields of
// GetBaseReportResponse.
func formGetBaseReportResponse(
	fields getbasereport.ResponseFields,
) getBaseReportResponseJSON {
	return getBaseReportResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
