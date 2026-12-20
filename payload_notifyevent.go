package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifyevent"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyEventRequest and NotifyEventResponse in OCPP 2.0.1 Part 2.
const (
	sectionNotifyEventRequest  = "Messages 1.38.1"
	sectionNotifyEventResponse = "Messages 1.38.2"
)

// notifyEventRequestJSON is the JSON form of NotifyEventRequest (Messages
// 1.38.1).
type notifyEventRequestJSON struct {
	GeneratedAt string              `json:"generatedAt"`
	Tbc         *bool               `json:"tbc,omitempty"`
	SeqNo       int32               `json:"seqNo"`
	EventData   []eventDataTypeJSON `json:"eventData"`
	CustomData  customDataJSON      `json:"customData,omitempty"`
}

// notifyEventResponseJSON is the JSON form of NotifyEventResponse (Messages
// 1.38.2).
type notifyEventResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyEvent decodes NotifyEventRequest and NotifyEventResponse.
func decodeNotifyEvent(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *notifyevent.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEventRequest,
			readNotifyEventRequest,
			notifyevent.NewRequest,
		)
	case *notifyevent.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEventResponse,
			readNotifyEventResponse,
			alwaysValid(notifyevent.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyEventRequest reads the fields of NotifyEventRequest.
func readNotifyEventRequest(obj *object) notifyevent.RequestFields {
	return notifyevent.RequestFields{
		GeneratedAt: required(obj, "generatedAt", dateTime()),
		Tbc:         optional(obj, "tbc", boolean),
		SeqNo:       required(obj, "seqNo", integer),
		EventData: required(
			obj,
			"eventData",
			list(
				"EventDataType",
				"1..*",
				class(
					"EventDataType",
					"Datatypes 2.22",
					readEventDataType,
					types.NewEventDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyEventResponse reads the fields of NotifyEventResponse.
func readNotifyEventResponse(obj *object) notifyevent.ResponseFields {
	return notifyevent.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyEvent encodes NotifyEventRequest and NotifyEventResponse.
func encodeNotifyEvent(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifyevent.Request:
		return encodeMessage(
			sectionNotifyEventRequest,
			fieldsNotifyEventRequest(value),
			notifyevent.NewRequest,
			formNotifyEventRequest,
		)
	case notifyevent.Response:
		return encodeMessage(
			sectionNotifyEventResponse,
			fieldsNotifyEventResponse(value),
			alwaysValid(notifyevent.NewResponse),
			formNotifyEventResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyEventRequest returns the fields of value.
func fieldsNotifyEventRequest(
	value notifyevent.Request,
) notifyevent.RequestFields {
	return notifyevent.RequestFields{
		GeneratedAt: value.GeneratedAt(),
		Tbc:         value.Tbc(),
		SeqNo:       value.SeqNo(),
		EventData:   value.EventData(),
		CustomData:  value.CustomData(),
	}
}

// fieldsNotifyEventResponse returns the fields of value.
func fieldsNotifyEventResponse(
	value notifyevent.Response,
) notifyevent.ResponseFields {
	return notifyevent.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyEventRequest returns the JSON form of the fields of
// NotifyEventRequest.
func formNotifyEventRequest(
	fields notifyevent.RequestFields,
) notifyEventRequestJSON {
	return notifyEventRequestJSON{
		GeneratedAt: dateTimeText(fields.GeneratedAt),
		Tbc:         fields.Tbc,
		SeqNo:       integerNumber(fields.SeqNo),
		EventData:   listOf(fields.EventData, encodeEventDataType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formNotifyEventResponse returns the JSON form of the fields of
// NotifyEventResponse.
func formNotifyEventResponse(
	fields notifyevent.ResponseFields,
) notifyEventResponseJSON {
	return notifyEventResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
