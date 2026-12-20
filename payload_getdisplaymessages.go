package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getdisplaymessages"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetDisplayMessagesRequest and GetDisplayMessagesResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionGetDisplayMessagesRequest  = "Messages 1.21.1"
	sectionGetDisplayMessagesResponse = "Messages 1.21.2"
)

// getDisplayMessagesRequestJSON is the JSON form of GetDisplayMessagesRequest
// (Messages 1.21.1).
type getDisplayMessagesRequestJSON struct {
	Id         []int32        `json:"id,omitempty"`
	RequestId  int32          `json:"requestId"`
	Priority   *string        `json:"priority,omitempty"`
	State      *string        `json:"state,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// getDisplayMessagesResponseJSON is the JSON form of GetDisplayMessagesResponse
// (Messages 1.21.2).
type getDisplayMessagesResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetDisplayMessages decodes GetDisplayMessagesRequest and
// GetDisplayMessagesResponse.
func decodeGetDisplayMessages(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getdisplaymessages.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetDisplayMessagesRequest,
			readGetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		)
	case *getdisplaymessages.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetDisplayMessagesResponse,
			readGetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetDisplayMessagesRequest reads the fields of GetDisplayMessagesRequest.
func readGetDisplayMessagesRequest(
	obj *object,
) getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:        optionalList(obj, "id", list("integer", "0..*", integer)),
		RequestId: required(obj, "requestId", integer),
		Priority: optional(
			obj,
			"priority",
			fromText(
				"MessagePriorityEnumType",
				types.ParseMessagePriorityEnumType,
			),
		),
		State: optional(
			obj,
			"state",
			fromText("MessageStateEnumType", types.ParseMessageStateEnumType),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetDisplayMessagesResponse reads the fields of
// GetDisplayMessagesResponse.
func readGetDisplayMessagesResponse(
	obj *object,
) getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GetDisplayMessagesStatusEnumType",
				types.ParseGetDisplayMessagesStatusEnumType,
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

// encodeGetDisplayMessages encodes GetDisplayMessagesRequest and
// GetDisplayMessagesResponse.
func encodeGetDisplayMessages(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getdisplaymessages.Request:
		return encodeMessage(
			sectionGetDisplayMessagesRequest,
			fieldsGetDisplayMessagesRequest(value),
			getdisplaymessages.NewRequest,
			formGetDisplayMessagesRequest,
		)
	case getdisplaymessages.Response:
		return encodeMessage(
			sectionGetDisplayMessagesResponse,
			fieldsGetDisplayMessagesResponse(value),
			getdisplaymessages.NewResponse,
			formGetDisplayMessagesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetDisplayMessagesRequest returns the fields of value.
func fieldsGetDisplayMessagesRequest(
	value getdisplaymessages.Request,
) getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:         value.Id(),
		RequestId:  value.RequestId(),
		Priority:   value.Priority(),
		State:      value.State(),
		CustomData: value.CustomData(),
	}
}

// fieldsGetDisplayMessagesResponse returns the fields of value.
func fieldsGetDisplayMessagesResponse(
	value getdisplaymessages.Response,
) getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetDisplayMessagesRequest returns the JSON form of the fields of
// GetDisplayMessagesRequest.
func formGetDisplayMessagesRequest(
	fields getdisplaymessages.RequestFields,
) getDisplayMessagesRequestJSON {
	return getDisplayMessagesRequestJSON{
		Id:         listOf(fields.Id, integerNumber),
		RequestId:  integerNumber(fields.RequestId),
		Priority:   optionalEnum(fields.Priority),
		State:      optionalEnum(fields.State),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetDisplayMessagesResponse returns the JSON form of the fields of
// GetDisplayMessagesResponse.
func formGetDisplayMessagesResponse(
	fields getdisplaymessages.ResponseFields,
) getDisplayMessagesResponseJSON {
	return getDisplayMessagesResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
