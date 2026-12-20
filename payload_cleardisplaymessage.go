package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/cleardisplaymessage"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ClearDisplayMessageRequest and ClearDisplayMessageResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionClearDisplayMessageRequest  = "Messages 1.8.1"
	sectionClearDisplayMessageResponse = "Messages 1.8.2"
)

// clearDisplayMessageRequestJSON is the JSON form of ClearDisplayMessageRequest
// (Messages 1.8.1).
type clearDisplayMessageRequestJSON struct {
	Id         int32          `json:"id"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// clearDisplayMessageResponseJSON is the JSON form of
// ClearDisplayMessageResponse (Messages 1.8.2).
type clearDisplayMessageResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeClearDisplayMessage decodes ClearDisplayMessageRequest and
// ClearDisplayMessageResponse.
func decodeClearDisplayMessage(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *cleardisplaymessage.Request:
		return true, decodeInto(
			target,
			payload,
			sectionClearDisplayMessageRequest,
			readClearDisplayMessageRequest,
			alwaysValid(cleardisplaymessage.NewRequest),
		)
	case *cleardisplaymessage.Response:
		return true, decodeInto(
			target,
			payload,
			sectionClearDisplayMessageResponse,
			readClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		)
	default:
		return false, nil
	}
}

// readClearDisplayMessageRequest reads the fields of
// ClearDisplayMessageRequest.
func readClearDisplayMessageRequest(
	obj *object,
) cleardisplaymessage.RequestFields {
	return cleardisplaymessage.RequestFields{
		Id:         required(obj, "id", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readClearDisplayMessageResponse reads the fields of
// ClearDisplayMessageResponse.
func readClearDisplayMessageResponse(
	obj *object,
) cleardisplaymessage.ResponseFields {
	return cleardisplaymessage.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ClearMessageStatusEnumType",
				types.ParseClearMessageStatusEnumType,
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

// encodeClearDisplayMessage encodes ClearDisplayMessageRequest and
// ClearDisplayMessageResponse.
func encodeClearDisplayMessage(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case cleardisplaymessage.Request:
		return encodeMessage(
			sectionClearDisplayMessageRequest,
			fieldsClearDisplayMessageRequest(value),
			alwaysValid(cleardisplaymessage.NewRequest),
			formClearDisplayMessageRequest,
		)
	case cleardisplaymessage.Response:
		return encodeMessage(
			sectionClearDisplayMessageResponse,
			fieldsClearDisplayMessageResponse(value),
			cleardisplaymessage.NewResponse,
			formClearDisplayMessageResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsClearDisplayMessageRequest returns the fields of value.
func fieldsClearDisplayMessageRequest(
	value cleardisplaymessage.Request,
) cleardisplaymessage.RequestFields {
	return cleardisplaymessage.RequestFields{
		Id:         value.Id(),
		CustomData: value.CustomData(),
	}
}

// fieldsClearDisplayMessageResponse returns the fields of value.
func fieldsClearDisplayMessageResponse(
	value cleardisplaymessage.Response,
) cleardisplaymessage.ResponseFields {
	return cleardisplaymessage.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formClearDisplayMessageRequest returns the JSON form of the fields of
// ClearDisplayMessageRequest.
func formClearDisplayMessageRequest(
	fields cleardisplaymessage.RequestFields,
) clearDisplayMessageRequestJSON {
	return clearDisplayMessageRequestJSON{
		Id:         integerNumber(fields.Id),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formClearDisplayMessageResponse returns the JSON form of the fields of
// ClearDisplayMessageResponse.
func formClearDisplayMessageResponse(
	fields cleardisplaymessage.ResponseFields,
) clearDisplayMessageResponseJSON {
	return clearDisplayMessageResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
