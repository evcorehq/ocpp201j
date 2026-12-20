package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/securityeventnotification"
)

// Sections of SecurityEventNotificationRequest and
// SecurityEventNotificationResponse in OCPP 2.0.1 Part 2.
const (
	sectionSecurityEventNotificationRequest  = "Messages 1.49.1"
	sectionSecurityEventNotificationResponse = "Messages 1.49.2"
)

// securityEventNotificationRequestJSON is the JSON form of
// SecurityEventNotificationRequest (Messages 1.49.1).
type securityEventNotificationRequestJSON struct {
	Type       string         `json:"type"`
	Timestamp  string         `json:"timestamp"`
	TechInfo   *string        `json:"techInfo,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// securityEventNotificationResponseJSON is the JSON form of
// SecurityEventNotificationResponse (Messages 1.49.2).
type securityEventNotificationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeSecurityEventNotification decodes SecurityEventNotificationRequest and
// SecurityEventNotificationResponse.
func decodeSecurityEventNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *securityeventnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSecurityEventNotificationRequest,
			readSecurityEventNotificationRequest,
			alwaysValid(securityeventnotification.NewRequest),
		)
	case *securityeventnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSecurityEventNotificationResponse,
			readSecurityEventNotificationResponse,
			alwaysValid(securityeventnotification.NewResponse),
		)
	default:
		return false, nil
	}
}

// readSecurityEventNotificationRequest reads the fields of
// SecurityEventNotificationRequest.
func readSecurityEventNotificationRequest(
	obj *object,
) securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       required(obj, "type", string50()),
		Timestamp:  required(obj, "timestamp", dateTime()),
		TechInfo:   optional(obj, "techInfo", string255()),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSecurityEventNotificationResponse reads the fields of
// SecurityEventNotificationResponse.
func readSecurityEventNotificationResponse(
	obj *object,
) securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeSecurityEventNotification encodes SecurityEventNotificationRequest and
// SecurityEventNotificationResponse.
func encodeSecurityEventNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case securityeventnotification.Request:
		return encodeMessage(
			sectionSecurityEventNotificationRequest,
			fieldsSecurityEventNotificationRequest(value),
			alwaysValid(securityeventnotification.NewRequest),
			formSecurityEventNotificationRequest,
		)
	case securityeventnotification.Response:
		return encodeMessage(
			sectionSecurityEventNotificationResponse,
			fieldsSecurityEventNotificationResponse(value),
			alwaysValid(securityeventnotification.NewResponse),
			formSecurityEventNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSecurityEventNotificationRequest returns the fields of value.
func fieldsSecurityEventNotificationRequest(
	value securityeventnotification.Request,
) securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       value.Type(),
		Timestamp:  value.Timestamp(),
		TechInfo:   value.TechInfo(),
		CustomData: value.CustomData(),
	}
}

// fieldsSecurityEventNotificationResponse returns the fields of value.
func fieldsSecurityEventNotificationResponse(
	value securityeventnotification.Response,
) securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formSecurityEventNotificationRequest returns the JSON form of the fields of
// SecurityEventNotificationRequest.
func formSecurityEventNotificationRequest(
	fields securityeventnotification.RequestFields,
) securityEventNotificationRequestJSON {
	return securityEventNotificationRequestJSON{
		Type:       text(fields.Type),
		Timestamp:  dateTimeText(fields.Timestamp),
		TechInfo:   optionalText(fields.TechInfo),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSecurityEventNotificationResponse returns the JSON form of the fields of
// SecurityEventNotificationResponse.
func formSecurityEventNotificationResponse(
	fields securityeventnotification.ResponseFields,
) securityEventNotificationResponseJSON {
	return securityEventNotificationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
