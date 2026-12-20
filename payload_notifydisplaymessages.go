package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifydisplaymessages"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyDisplayMessagesRequest and NotifyDisplayMessagesResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionNotifyDisplayMessagesRequest  = "Messages 1.35.1"
	sectionNotifyDisplayMessagesResponse = "Messages 1.35.2"
)

// notifyDisplayMessagesRequestJSON is the JSON form of
// NotifyDisplayMessagesRequest (Messages 1.35.1).
type notifyDisplayMessagesRequestJSON struct {
	RequestId   int32                 `json:"requestId"`
	Tbc         *bool                 `json:"tbc,omitempty"`
	MessageInfo []messageInfoTypeJSON `json:"messageInfo,omitempty"`
	CustomData  customDataJSON        `json:"customData,omitempty"`
}

// notifyDisplayMessagesResponseJSON is the JSON form of
// NotifyDisplayMessagesResponse (Messages 1.35.2).
type notifyDisplayMessagesResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyDisplayMessages decodes NotifyDisplayMessagesRequest and
// NotifyDisplayMessagesResponse.
func decodeNotifyDisplayMessages(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifydisplaymessages.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyDisplayMessagesRequest,
			readNotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		)
	case *notifydisplaymessages.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyDisplayMessagesResponse,
			readNotifyDisplayMessagesResponse,
			alwaysValid(notifydisplaymessages.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyDisplayMessagesRequest reads the fields of
// NotifyDisplayMessagesRequest.
func readNotifyDisplayMessagesRequest(
	obj *object,
) notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId: required(obj, "requestId", integer),
		Tbc:       optional(obj, "tbc", boolean),
		MessageInfo: optionalList(
			obj,
			"messageInfo",
			list(
				"MessageInfoType",
				"0..*",
				class(
					"MessageInfoType",
					"Datatypes 2.31",
					readMessageInfoType,
					types.NewMessageInfoType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyDisplayMessagesResponse reads the fields of
// NotifyDisplayMessagesResponse.
func readNotifyDisplayMessagesResponse(
	obj *object,
) notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyDisplayMessages encodes NotifyDisplayMessagesRequest and
// NotifyDisplayMessagesResponse.
func encodeNotifyDisplayMessages(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifydisplaymessages.Request:
		return encodeMessage(
			sectionNotifyDisplayMessagesRequest,
			fieldsNotifyDisplayMessagesRequest(value),
			notifydisplaymessages.NewRequest,
			formNotifyDisplayMessagesRequest,
		)
	case notifydisplaymessages.Response:
		return encodeMessage(
			sectionNotifyDisplayMessagesResponse,
			fieldsNotifyDisplayMessagesResponse(value),
			alwaysValid(notifydisplaymessages.NewResponse),
			formNotifyDisplayMessagesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyDisplayMessagesRequest returns the fields of value.
func fieldsNotifyDisplayMessagesRequest(
	value notifydisplaymessages.Request,
) notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId:   value.RequestId(),
		Tbc:         value.Tbc(),
		MessageInfo: value.MessageInfo(),
		CustomData:  value.CustomData(),
	}
}

// fieldsNotifyDisplayMessagesResponse returns the fields of value.
func fieldsNotifyDisplayMessagesResponse(
	value notifydisplaymessages.Response,
) notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyDisplayMessagesRequest returns the JSON form of the fields of
// NotifyDisplayMessagesRequest.
func formNotifyDisplayMessagesRequest(
	fields notifydisplaymessages.RequestFields,
) notifyDisplayMessagesRequestJSON {
	return notifyDisplayMessagesRequestJSON{
		RequestId:   integerNumber(fields.RequestId),
		Tbc:         fields.Tbc,
		MessageInfo: listOf(fields.MessageInfo, encodeMessageInfoType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formNotifyDisplayMessagesResponse returns the JSON form of the fields of
// NotifyDisplayMessagesResponse.
func formNotifyDisplayMessagesResponse(
	fields notifydisplaymessages.ResponseFields,
) notifyDisplayMessagesResponseJSON {
	return notifyDisplayMessagesResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
