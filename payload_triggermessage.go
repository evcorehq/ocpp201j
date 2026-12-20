package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/triggermessage"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of TriggerMessageRequest and TriggerMessageResponse in OCPP 2.0.1
// Part 2.
const (
	sectionTriggerMessageRequest  = "Messages 1.61.1"
	sectionTriggerMessageResponse = "Messages 1.61.2"
)

// triggerMessageRequestJSON is the JSON form of TriggerMessageRequest (Messages
// 1.61.1).
type triggerMessageRequestJSON struct {
	RequestedMessage string         `json:"requestedMessage"`
	Evse             *evseTypeJSON  `json:"evse,omitempty"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// triggerMessageResponseJSON is the JSON form of TriggerMessageResponse
// (Messages 1.61.2).
type triggerMessageResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeTriggerMessage decodes TriggerMessageRequest and
// TriggerMessageResponse.
func decodeTriggerMessage(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *triggermessage.Request:
		return true, decodeInto(
			target,
			payload,
			sectionTriggerMessageRequest,
			readTriggerMessageRequest,
			triggermessage.NewRequest,
		)
	case *triggermessage.Response:
		return true, decodeInto(
			target,
			payload,
			sectionTriggerMessageResponse,
			readTriggerMessageResponse,
			triggermessage.NewResponse,
		)
	default:
		return false, nil
	}
}

// readTriggerMessageRequest reads the fields of TriggerMessageRequest.
func readTriggerMessageRequest(obj *object) triggermessage.RequestFields {
	return triggermessage.RequestFields{
		RequestedMessage: required(
			obj,
			"requestedMessage",
			fromText(
				"MessageTriggerEnumType",
				types.ParseMessageTriggerEnumType,
			),
		),
		Evse: optional(
			obj,
			"evse",
			class(
				"EVSEType",
				"Datatypes 2.23",
				readEVSEType,
				types.NewEVSEType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readTriggerMessageResponse reads the fields of TriggerMessageResponse.
func readTriggerMessageResponse(obj *object) triggermessage.ResponseFields {
	return triggermessage.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"TriggerMessageStatusEnumType",
				types.ParseTriggerMessageStatusEnumType,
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

// encodeTriggerMessage encodes TriggerMessageRequest and
// TriggerMessageResponse.
func encodeTriggerMessage(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case triggermessage.Request:
		return encodeMessage(
			sectionTriggerMessageRequest,
			fieldsTriggerMessageRequest(value),
			triggermessage.NewRequest,
			formTriggerMessageRequest,
		)
	case triggermessage.Response:
		return encodeMessage(
			sectionTriggerMessageResponse,
			fieldsTriggerMessageResponse(value),
			triggermessage.NewResponse,
			formTriggerMessageResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsTriggerMessageRequest returns the fields of value.
func fieldsTriggerMessageRequest(
	value triggermessage.Request,
) triggermessage.RequestFields {
	return triggermessage.RequestFields{
		RequestedMessage: value.RequestedMessage(),
		Evse:             value.Evse(),
		CustomData:       value.CustomData(),
	}
}

// fieldsTriggerMessageResponse returns the fields of value.
func fieldsTriggerMessageResponse(
	value triggermessage.Response,
) triggermessage.ResponseFields {
	return triggermessage.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formTriggerMessageRequest returns the JSON form of the fields of
// TriggerMessageRequest.
func formTriggerMessageRequest(
	fields triggermessage.RequestFields,
) triggerMessageRequestJSON {
	return triggerMessageRequestJSON{
		RequestedMessage: enum(fields.RequestedMessage),
		Evse:             optionalClass(fields.Evse, encodeEVSEType),
		CustomData:       optionalCustomData(fields.CustomData),
	}
}

// formTriggerMessageResponse returns the JSON form of the fields of
// TriggerMessageResponse.
func formTriggerMessageResponse(
	fields triggermessage.ResponseFields,
) triggerMessageResponseJSON {
	return triggerMessageResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
