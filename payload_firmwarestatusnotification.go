package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/firmwarestatusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of FirmwareStatusNotificationRequest and
// FirmwareStatusNotificationResponse in OCPP 2.0.1 Part 2.
const (
	sectionFirmwareStatusNotificationRequest  = "Messages 1.15.1"
	sectionFirmwareStatusNotificationResponse = "Messages 1.15.2"
)

// firmwareStatusNotificationRequestJSON is the JSON form of
// FirmwareStatusNotificationRequest (Messages 1.15.1).
type firmwareStatusNotificationRequestJSON struct {
	Status     string         `json:"status"`
	RequestId  *int32         `json:"requestId,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// firmwareStatusNotificationResponseJSON is the JSON form of
// FirmwareStatusNotificationResponse (Messages 1.15.2).
type firmwareStatusNotificationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeFirmwareStatusNotification decodes FirmwareStatusNotificationRequest
// and FirmwareStatusNotificationResponse.
func decodeFirmwareStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *firmwarestatusnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionFirmwareStatusNotificationRequest,
			readFirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		)
	case *firmwarestatusnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionFirmwareStatusNotificationResponse,
			readFirmwareStatusNotificationResponse,
			alwaysValid(firmwarestatusnotification.NewResponse),
		)
	default:
		return false, nil
	}
}

// readFirmwareStatusNotificationRequest reads the fields of
// FirmwareStatusNotificationRequest.
func readFirmwareStatusNotificationRequest(
	obj *object,
) firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status: required(
			obj,
			"status",
			fromText(
				"FirmwareStatusEnumType",
				types.ParseFirmwareStatusEnumType,
			),
		),
		RequestId:  optional(obj, "requestId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readFirmwareStatusNotificationResponse reads the fields of
// FirmwareStatusNotificationResponse.
func readFirmwareStatusNotificationResponse(
	obj *object,
) firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeFirmwareStatusNotification encodes FirmwareStatusNotificationRequest
// and FirmwareStatusNotificationResponse.
func encodeFirmwareStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case firmwarestatusnotification.Request:
		return encodeMessage(
			sectionFirmwareStatusNotificationRequest,
			fieldsFirmwareStatusNotificationRequest(value),
			firmwarestatusnotification.NewRequest,
			formFirmwareStatusNotificationRequest,
		)
	case firmwarestatusnotification.Response:
		return encodeMessage(
			sectionFirmwareStatusNotificationResponse,
			fieldsFirmwareStatusNotificationResponse(value),
			alwaysValid(firmwarestatusnotification.NewResponse),
			formFirmwareStatusNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsFirmwareStatusNotificationRequest returns the fields of value.
func fieldsFirmwareStatusNotificationRequest(
	value firmwarestatusnotification.Request,
) firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status:     value.Status(),
		RequestId:  value.RequestId(),
		CustomData: value.CustomData(),
	}
}

// fieldsFirmwareStatusNotificationResponse returns the fields of value.
func fieldsFirmwareStatusNotificationResponse(
	value firmwarestatusnotification.Response,
) firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formFirmwareStatusNotificationRequest returns the JSON form of the fields of
// FirmwareStatusNotificationRequest.
func formFirmwareStatusNotificationRequest(
	fields firmwarestatusnotification.RequestFields,
) firmwareStatusNotificationRequestJSON {
	return firmwareStatusNotificationRequestJSON{
		Status:     enum(fields.Status),
		RequestId:  optionalInteger(fields.RequestId),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formFirmwareStatusNotificationResponse returns the JSON form of the fields of
// FirmwareStatusNotificationResponse.
func formFirmwareStatusNotificationResponse(
	fields firmwarestatusnotification.ResponseFields,
) firmwareStatusNotificationResponseJSON {
	return firmwareStatusNotificationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
