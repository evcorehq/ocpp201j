package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/statusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of StatusNotificationRequest and StatusNotificationResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionStatusNotificationRequest  = "Messages 1.59.1"
	sectionStatusNotificationResponse = "Messages 1.59.2"
)

// statusNotificationRequestJSON is the JSON form of StatusNotificationRequest
// (Messages 1.59.1).
type statusNotificationRequestJSON struct {
	Timestamp       string         `json:"timestamp"`
	ConnectorStatus string         `json:"connectorStatus"`
	EvseId          int32          `json:"evseId"`
	ConnectorId     int32          `json:"connectorId"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// statusNotificationResponseJSON is the JSON form of StatusNotificationResponse
// (Messages 1.59.2).
type statusNotificationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeStatusNotification decodes StatusNotificationRequest and
// StatusNotificationResponse.
func decodeStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *statusnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionStatusNotificationRequest,
			readStatusNotificationRequest,
			statusnotification.NewRequest,
		)
	case *statusnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionStatusNotificationResponse,
			readStatusNotificationResponse,
			alwaysValid(statusnotification.NewResponse),
		)
	default:
		return false, nil
	}
}

// readStatusNotificationRequest reads the fields of StatusNotificationRequest.
func readStatusNotificationRequest(
	obj *object,
) statusnotification.RequestFields {
	return statusnotification.RequestFields{
		Timestamp: required(obj, "timestamp", dateTime()),
		ConnectorStatus: required(
			obj,
			"connectorStatus",
			fromText(
				"ConnectorStatusEnumType",
				types.ParseConnectorStatusEnumType,
			),
		),
		EvseId:      required(obj, "evseId", integer),
		ConnectorId: required(obj, "connectorId", integer),
		CustomData:  optional(obj, "customData", customData),
	}
}

// readStatusNotificationResponse reads the fields of
// StatusNotificationResponse.
func readStatusNotificationResponse(
	obj *object,
) statusnotification.ResponseFields {
	return statusnotification.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeStatusNotification encodes StatusNotificationRequest and
// StatusNotificationResponse.
func encodeStatusNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case statusnotification.Request:
		return encodeMessage(
			sectionStatusNotificationRequest,
			fieldsStatusNotificationRequest(value),
			statusnotification.NewRequest,
			formStatusNotificationRequest,
		)
	case statusnotification.Response:
		return encodeMessage(
			sectionStatusNotificationResponse,
			fieldsStatusNotificationResponse(value),
			alwaysValid(statusnotification.NewResponse),
			formStatusNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsStatusNotificationRequest returns the fields of value.
func fieldsStatusNotificationRequest(
	value statusnotification.Request,
) statusnotification.RequestFields {
	return statusnotification.RequestFields{
		Timestamp:       value.Timestamp(),
		ConnectorStatus: value.ConnectorStatus(),
		EvseId:          value.EvseId(),
		ConnectorId:     value.ConnectorId(),
		CustomData:      value.CustomData(),
	}
}

// fieldsStatusNotificationResponse returns the fields of value.
func fieldsStatusNotificationResponse(
	value statusnotification.Response,
) statusnotification.ResponseFields {
	return statusnotification.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formStatusNotificationRequest returns the JSON form of the fields of
// StatusNotificationRequest.
func formStatusNotificationRequest(
	fields statusnotification.RequestFields,
) statusNotificationRequestJSON {
	return statusNotificationRequestJSON{
		Timestamp:       dateTimeText(fields.Timestamp),
		ConnectorStatus: enum(fields.ConnectorStatus),
		EvseId:          integerNumber(fields.EvseId),
		ConnectorId:     integerNumber(fields.ConnectorId),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formStatusNotificationResponse returns the JSON form of the fields of
// StatusNotificationResponse.
func formStatusNotificationResponse(
	fields statusnotification.ResponseFields,
) statusNotificationResponseJSON {
	return statusNotificationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
