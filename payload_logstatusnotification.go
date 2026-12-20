package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/logstatusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of LogStatusNotificationRequest and LogStatusNotificationResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionLogStatusNotificationRequest  = "Messages 1.31.1"
	sectionLogStatusNotificationResponse = "Messages 1.31.2"
)

// logStatusNotificationRequestJSON is the JSON form of
// LogStatusNotificationRequest (Messages 1.31.1).
type logStatusNotificationRequestJSON struct {
	Status     string         `json:"status"`
	RequestId  *int32         `json:"requestId,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// logStatusNotificationResponseJSON is the JSON form of
// LogStatusNotificationResponse (Messages 1.31.2).
type logStatusNotificationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeLogStatusNotification decodes LogStatusNotificationRequest and
// LogStatusNotificationResponse.
func decodeLogStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *logstatusnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionLogStatusNotificationRequest,
			readLogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		)
	case *logstatusnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionLogStatusNotificationResponse,
			readLogStatusNotificationResponse,
			alwaysValid(logstatusnotification.NewResponse),
		)
	default:
		return false, nil
	}
}

// readLogStatusNotificationRequest reads the fields of
// LogStatusNotificationRequest.
func readLogStatusNotificationRequest(
	obj *object,
) logstatusnotification.RequestFields {
	return logstatusnotification.RequestFields{
		Status: required(
			obj,
			"status",
			fromText(
				"UploadLogStatusEnumType",
				types.ParseUploadLogStatusEnumType,
			),
		),
		RequestId:  optional(obj, "requestId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readLogStatusNotificationResponse reads the fields of
// LogStatusNotificationResponse.
func readLogStatusNotificationResponse(
	obj *object,
) logstatusnotification.ResponseFields {
	return logstatusnotification.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeLogStatusNotification encodes LogStatusNotificationRequest and
// LogStatusNotificationResponse.
func encodeLogStatusNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case logstatusnotification.Request:
		return encodeMessage(
			sectionLogStatusNotificationRequest,
			fieldsLogStatusNotificationRequest(value),
			logstatusnotification.NewRequest,
			formLogStatusNotificationRequest,
		)
	case logstatusnotification.Response:
		return encodeMessage(
			sectionLogStatusNotificationResponse,
			fieldsLogStatusNotificationResponse(value),
			alwaysValid(logstatusnotification.NewResponse),
			formLogStatusNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsLogStatusNotificationRequest returns the fields of value.
func fieldsLogStatusNotificationRequest(
	value logstatusnotification.Request,
) logstatusnotification.RequestFields {
	return logstatusnotification.RequestFields{
		Status:     value.Status(),
		RequestId:  value.RequestId(),
		CustomData: value.CustomData(),
	}
}

// fieldsLogStatusNotificationResponse returns the fields of value.
func fieldsLogStatusNotificationResponse(
	value logstatusnotification.Response,
) logstatusnotification.ResponseFields {
	return logstatusnotification.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formLogStatusNotificationRequest returns the JSON form of the fields of
// LogStatusNotificationRequest.
func formLogStatusNotificationRequest(
	fields logstatusnotification.RequestFields,
) logStatusNotificationRequestJSON {
	return logStatusNotificationRequestJSON{
		Status:     enum(fields.Status),
		RequestId:  optionalInteger(fields.RequestId),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formLogStatusNotificationResponse returns the JSON form of the fields of
// LogStatusNotificationResponse.
func formLogStatusNotificationResponse(
	fields logstatusnotification.ResponseFields,
) logStatusNotificationResponseJSON {
	return logStatusNotificationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
