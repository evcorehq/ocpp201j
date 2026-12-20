package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setdisplaymessage"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetDisplayMessageRequest and SetDisplayMessageResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionSetDisplayMessageRequest  = "Messages 1.52.1"
	sectionSetDisplayMessageResponse = "Messages 1.52.2"
)

// setDisplayMessageRequestJSON is the JSON form of SetDisplayMessageRequest
// (Messages 1.52.1).
type setDisplayMessageRequestJSON struct {
	Message    messageInfoTypeJSON `json:"message"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// setDisplayMessageResponseJSON is the JSON form of SetDisplayMessageResponse
// (Messages 1.52.2).
type setDisplayMessageResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSetDisplayMessage decodes SetDisplayMessageRequest and
// SetDisplayMessageResponse.
func decodeSetDisplayMessage(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setdisplaymessage.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetDisplayMessageRequest,
			readSetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		)
	case *setdisplaymessage.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetDisplayMessageResponse,
			readSetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetDisplayMessageRequest reads the fields of SetDisplayMessageRequest.
func readSetDisplayMessageRequest(obj *object) setdisplaymessage.RequestFields {
	return setdisplaymessage.RequestFields{
		Message: required(
			obj,
			"message",
			class(
				"MessageInfoType",
				"Datatypes 2.31",
				readMessageInfoType,
				types.NewMessageInfoType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetDisplayMessageResponse reads the fields of SetDisplayMessageResponse.
func readSetDisplayMessageResponse(
	obj *object,
) setdisplaymessage.ResponseFields {
	return setdisplaymessage.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"DisplayMessageStatusEnumType",
				types.ParseDisplayMessageStatusEnumType,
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

// encodeSetDisplayMessage encodes SetDisplayMessageRequest and
// SetDisplayMessageResponse.
func encodeSetDisplayMessage(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setdisplaymessage.Request:
		return encodeMessage(
			sectionSetDisplayMessageRequest,
			fieldsSetDisplayMessageRequest(value),
			setdisplaymessage.NewRequest,
			formSetDisplayMessageRequest,
		)
	case setdisplaymessage.Response:
		return encodeMessage(
			sectionSetDisplayMessageResponse,
			fieldsSetDisplayMessageResponse(value),
			setdisplaymessage.NewResponse,
			formSetDisplayMessageResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetDisplayMessageRequest returns the fields of value.
func fieldsSetDisplayMessageRequest(
	value setdisplaymessage.Request,
) setdisplaymessage.RequestFields {
	return setdisplaymessage.RequestFields{
		Message:    value.Message(),
		CustomData: value.CustomData(),
	}
}

// fieldsSetDisplayMessageResponse returns the fields of value.
func fieldsSetDisplayMessageResponse(
	value setdisplaymessage.Response,
) setdisplaymessage.ResponseFields {
	return setdisplaymessage.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSetDisplayMessageRequest returns the JSON form of the fields of
// SetDisplayMessageRequest.
func formSetDisplayMessageRequest(
	fields setdisplaymessage.RequestFields,
) setDisplayMessageRequestJSON {
	return setDisplayMessageRequestJSON{
		Message:    encodeMessageInfoType(fields.Message),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSetDisplayMessageResponse returns the JSON form of the fields of
// SetDisplayMessageResponse.
func formSetDisplayMessageResponse(
	fields setdisplaymessage.ResponseFields,
) setDisplayMessageResponseJSON {
	return setDisplayMessageResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
