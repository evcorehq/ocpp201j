package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/publishfirmwarestatusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of PublishFirmwareStatusNotificationRequest and
// PublishFirmwareStatusNotificationResponse in OCPP 2.0.1 Part 2.
const (
	sectionPublishFirmwareStatusNotificationRequest  = "Messages 1.42.1"
	sectionPublishFirmwareStatusNotificationResponse = "Messages 1.42.2"
)

// publishFirmwareStatusNotificationRequestJSON is the JSON form of
// PublishFirmwareStatusNotificationRequest (Messages 1.42.1).
type publishFirmwareStatusNotificationRequestJSON struct {
	Status     string         `json:"status"`
	Location   []string       `json:"location,omitempty"`
	RequestId  *int32         `json:"requestId,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// publishFirmwareStatusNotificationResponseJSON is the JSON form of
// PublishFirmwareStatusNotificationResponse (Messages 1.42.2).
type publishFirmwareStatusNotificationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodePublishFirmwareStatusNotification decodes
// PublishFirmwareStatusNotificationRequest and
// PublishFirmwareStatusNotificationResponse.
func decodePublishFirmwareStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *publishfirmwarestatusnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionPublishFirmwareStatusNotificationRequest,
			readPublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		)
	case *publishfirmwarestatusnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionPublishFirmwareStatusNotificationResponse,
			readPublishFirmwareStatusNotificationResponse,
			alwaysValid(publishfirmwarestatusnotification.NewResponse),
		)
	default:
		return false, nil
	}
}

// readPublishFirmwareStatusNotificationRequest reads the fields of
// PublishFirmwareStatusNotificationRequest.
func readPublishFirmwareStatusNotificationRequest(
	obj *object,
) publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status: required(
			obj,
			"status",
			fromText(
				"PublishFirmwareStatusEnumType",
				types.ParsePublishFirmwareStatusEnumType,
			),
		),
		Location: optionalList(
			obj,
			"location",
			list("string[0..512]", "0..*", string512()),
		),
		RequestId:  optional(obj, "requestId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readPublishFirmwareStatusNotificationResponse reads the fields of
// PublishFirmwareStatusNotificationResponse.
func readPublishFirmwareStatusNotificationResponse(
	obj *object,
) publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodePublishFirmwareStatusNotification encodes
// PublishFirmwareStatusNotificationRequest and
// PublishFirmwareStatusNotificationResponse.
func encodePublishFirmwareStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case publishfirmwarestatusnotification.Request:
		return encodeMessage(
			sectionPublishFirmwareStatusNotificationRequest,
			fieldsPublishFirmwareStatusNotificationRequest(value),
			publishfirmwarestatusnotification.NewRequest,
			formPublishFirmwareStatusNotificationRequest,
		)
	case publishfirmwarestatusnotification.Response:
		return encodeMessage(
			sectionPublishFirmwareStatusNotificationResponse,
			fieldsPublishFirmwareStatusNotificationResponse(value),
			alwaysValid(publishfirmwarestatusnotification.NewResponse),
			formPublishFirmwareStatusNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsPublishFirmwareStatusNotificationRequest returns the fields of value.
func fieldsPublishFirmwareStatusNotificationRequest(
	value publishfirmwarestatusnotification.Request,
) publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status:     value.Status(),
		Location:   value.Location(),
		RequestId:  value.RequestId(),
		CustomData: value.CustomData(),
	}
}

// fieldsPublishFirmwareStatusNotificationResponse returns the fields of value.
func fieldsPublishFirmwareStatusNotificationResponse(
	value publishfirmwarestatusnotification.Response,
) publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formPublishFirmwareStatusNotificationRequest returns the JSON form of the
// fields of PublishFirmwareStatusNotificationRequest.
func formPublishFirmwareStatusNotificationRequest(
	fields publishfirmwarestatusnotification.RequestFields,
) publishFirmwareStatusNotificationRequestJSON {
	return publishFirmwareStatusNotificationRequestJSON{
		Status:     enum(fields.Status),
		Location:   listOf(fields.Location, text[types.String512]),
		RequestId:  optionalInteger(fields.RequestId),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formPublishFirmwareStatusNotificationResponse returns the JSON form of the
// fields of PublishFirmwareStatusNotificationResponse.
func formPublishFirmwareStatusNotificationResponse(
	fields publishfirmwarestatusnotification.ResponseFields,
) publishFirmwareStatusNotificationResponseJSON {
	return publishFirmwareStatusNotificationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
