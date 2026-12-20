package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifyreport"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyReportRequest and NotifyReportResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionNotifyReportRequest  = "Messages 1.40.1"
	sectionNotifyReportResponse = "Messages 1.40.2"
)

// notifyReportRequestJSON is the JSON form of NotifyReportRequest (Messages
// 1.40.1).
type notifyReportRequestJSON struct {
	RequestId   int32                `json:"requestId"`
	GeneratedAt string               `json:"generatedAt"`
	Tbc         *bool                `json:"tbc,omitempty"`
	SeqNo       int32                `json:"seqNo"`
	ReportData  []reportDataTypeJSON `json:"reportData,omitempty"`
	CustomData  customDataJSON       `json:"customData,omitempty"`
}

// notifyReportResponseJSON is the JSON form of NotifyReportResponse (Messages
// 1.40.2).
type notifyReportResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyReport decodes NotifyReportRequest and NotifyReportResponse.
func decodeNotifyReport(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *notifyreport.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyReportRequest,
			readNotifyReportRequest,
			notifyreport.NewRequest,
		)
	case *notifyreport.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyReportResponse,
			readNotifyReportResponse,
			alwaysValid(notifyreport.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyReportRequest reads the fields of NotifyReportRequest.
func readNotifyReportRequest(obj *object) notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   required(obj, "requestId", integer),
		GeneratedAt: required(obj, "generatedAt", dateTime()),
		Tbc:         optional(obj, "tbc", boolean),
		SeqNo:       required(obj, "seqNo", integer),
		ReportData: optionalList(
			obj,
			"reportData",
			list(
				"ReportDataType",
				"0..*",
				class(
					"ReportDataType",
					"Datatypes 2.38",
					readReportDataType,
					types.NewReportDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyReportResponse reads the fields of NotifyReportResponse.
func readNotifyReportResponse(obj *object) notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyReport encodes NotifyReportRequest and NotifyReportResponse.
func encodeNotifyReport(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifyreport.Request:
		return encodeMessage(
			sectionNotifyReportRequest,
			fieldsNotifyReportRequest(value),
			notifyreport.NewRequest,
			formNotifyReportRequest,
		)
	case notifyreport.Response:
		return encodeMessage(
			sectionNotifyReportResponse,
			fieldsNotifyReportResponse(value),
			alwaysValid(notifyreport.NewResponse),
			formNotifyReportResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyReportRequest returns the fields of value.
func fieldsNotifyReportRequest(
	value notifyreport.Request,
) notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   value.RequestId(),
		GeneratedAt: value.GeneratedAt(),
		Tbc:         value.Tbc(),
		SeqNo:       value.SeqNo(),
		ReportData:  value.ReportData(),
		CustomData:  value.CustomData(),
	}
}

// fieldsNotifyReportResponse returns the fields of value.
func fieldsNotifyReportResponse(
	value notifyreport.Response,
) notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyReportRequest returns the JSON form of the fields of
// NotifyReportRequest.
func formNotifyReportRequest(
	fields notifyreport.RequestFields,
) notifyReportRequestJSON {
	return notifyReportRequestJSON{
		RequestId:   integerNumber(fields.RequestId),
		GeneratedAt: dateTimeText(fields.GeneratedAt),
		Tbc:         fields.Tbc,
		SeqNo:       integerNumber(fields.SeqNo),
		ReportData:  listOf(fields.ReportData, encodeReportDataType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formNotifyReportResponse returns the JSON form of the fields of
// NotifyReportResponse.
func formNotifyReportResponse(
	fields notifyreport.ResponseFields,
) notifyReportResponseJSON {
	return notifyReportResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
