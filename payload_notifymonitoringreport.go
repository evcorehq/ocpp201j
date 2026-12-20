package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifymonitoringreport"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyMonitoringReportRequest and NotifyMonitoringReportResponse
// in OCPP 2.0.1 Part 2.
const (
	sectionNotifyMonitoringReportRequest  = "Messages 1.39.1"
	sectionNotifyMonitoringReportResponse = "Messages 1.39.2"
)

// notifyMonitoringReportRequestJSON is the JSON form of
// NotifyMonitoringReportRequest (Messages 1.39.1).
type notifyMonitoringReportRequestJSON struct {
	RequestId   int32                    `json:"requestId"`
	Tbc         *bool                    `json:"tbc,omitempty"`
	SeqNo       int32                    `json:"seqNo"`
	GeneratedAt string                   `json:"generatedAt"`
	Monitor     []monitoringDataTypeJSON `json:"monitor,omitempty"`
	CustomData  customDataJSON           `json:"customData,omitempty"`
}

// notifyMonitoringReportResponseJSON is the JSON form of
// NotifyMonitoringReportResponse (Messages 1.39.2).
type notifyMonitoringReportResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyMonitoringReport decodes NotifyMonitoringReportRequest and
// NotifyMonitoringReportResponse.
func decodeNotifyMonitoringReport(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifymonitoringreport.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyMonitoringReportRequest,
			readNotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		)
	case *notifymonitoringreport.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyMonitoringReportResponse,
			readNotifyMonitoringReportResponse,
			alwaysValid(notifymonitoringreport.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyMonitoringReportRequest reads the fields of
// NotifyMonitoringReportRequest.
func readNotifyMonitoringReportRequest(
	obj *object,
) notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   required(obj, "requestId", integer),
		Tbc:         optional(obj, "tbc", boolean),
		SeqNo:       required(obj, "seqNo", integer),
		GeneratedAt: required(obj, "generatedAt", dateTime()),
		Monitor: optionalList(
			obj,
			"monitor",
			list(
				"MonitoringDataType",
				"0..*",
				class(
					"MonitoringDataType",
					"Datatypes 2.34",
					readMonitoringDataType,
					types.NewMonitoringDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyMonitoringReportResponse reads the fields of
// NotifyMonitoringReportResponse.
func readNotifyMonitoringReportResponse(
	obj *object,
) notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyMonitoringReport encodes NotifyMonitoringReportRequest and
// NotifyMonitoringReportResponse.
func encodeNotifyMonitoringReport(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifymonitoringreport.Request:
		return encodeMessage(
			sectionNotifyMonitoringReportRequest,
			fieldsNotifyMonitoringReportRequest(value),
			notifymonitoringreport.NewRequest,
			formNotifyMonitoringReportRequest,
		)
	case notifymonitoringreport.Response:
		return encodeMessage(
			sectionNotifyMonitoringReportResponse,
			fieldsNotifyMonitoringReportResponse(value),
			alwaysValid(notifymonitoringreport.NewResponse),
			formNotifyMonitoringReportResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyMonitoringReportRequest returns the fields of value.
func fieldsNotifyMonitoringReportRequest(
	value notifymonitoringreport.Request,
) notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   value.RequestId(),
		Tbc:         value.Tbc(),
		SeqNo:       value.SeqNo(),
		GeneratedAt: value.GeneratedAt(),
		Monitor:     value.Monitor(),
		CustomData:  value.CustomData(),
	}
}

// fieldsNotifyMonitoringReportResponse returns the fields of value.
func fieldsNotifyMonitoringReportResponse(
	value notifymonitoringreport.Response,
) notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyMonitoringReportRequest returns the JSON form of the fields of
// NotifyMonitoringReportRequest.
func formNotifyMonitoringReportRequest(
	fields notifymonitoringreport.RequestFields,
) notifyMonitoringReportRequestJSON {
	return notifyMonitoringReportRequestJSON{
		RequestId:   integerNumber(fields.RequestId),
		Tbc:         fields.Tbc,
		SeqNo:       integerNumber(fields.SeqNo),
		GeneratedAt: dateTimeText(fields.GeneratedAt),
		Monitor:     listOf(fields.Monitor, encodeMonitoringDataType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formNotifyMonitoringReportResponse returns the JSON form of the fields of
// NotifyMonitoringReportResponse.
func formNotifyMonitoringReportResponse(
	fields notifymonitoringreport.ResponseFields,
) notifyMonitoringReportResponseJSON {
	return notifyMonitoringReportResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
