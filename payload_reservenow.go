package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/reservenow"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ReserveNowRequest and ReserveNowResponse in OCPP 2.0.1 Part 2.
const (
	sectionReserveNowRequest  = "Messages 1.47.1"
	sectionReserveNowResponse = "Messages 1.47.2"
)

// reserveNowRequestJSON is the JSON form of ReserveNowRequest (Messages
// 1.47.1).
type reserveNowRequestJSON struct {
	Id             int32            `json:"id"`
	ExpiryDateTime string           `json:"expiryDateTime"`
	ConnectorType  *string          `json:"connectorType,omitempty"`
	EvseId         *int32           `json:"evseId,omitempty"`
	IdToken        idTokenTypeJSON  `json:"idToken"`
	GroupIdToken   *idTokenTypeJSON `json:"groupIdToken,omitempty"`
	CustomData     customDataJSON   `json:"customData,omitempty"`
}

// reserveNowResponseJSON is the JSON form of ReserveNowResponse (Messages
// 1.47.2).
type reserveNowResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeReserveNow decodes ReserveNowRequest and ReserveNowResponse.
func decodeReserveNow(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *reservenow.Request:
		return true, decodeInto(
			target,
			payload,
			sectionReserveNowRequest,
			readReserveNowRequest,
			reservenow.NewRequest,
		)
	case *reservenow.Response:
		return true, decodeInto(
			target,
			payload,
			sectionReserveNowResponse,
			readReserveNowResponse,
			reservenow.NewResponse,
		)
	default:
		return false, nil
	}
}

// readReserveNowRequest reads the fields of ReserveNowRequest.
func readReserveNowRequest(obj *object) reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             required(obj, "id", integer),
		ExpiryDateTime: required(obj, "expiryDateTime", dateTime()),
		ConnectorType: optional(
			obj,
			"connectorType",
			fromText("ConnectorEnumType", types.ParseConnectorEnumType),
		),
		EvseId: optional(obj, "evseId", integer),
		IdToken: required(
			obj,
			"idToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		GroupIdToken: optional(
			obj,
			"groupIdToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readReserveNowResponse reads the fields of ReserveNowResponse.
func readReserveNowResponse(obj *object) reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ReserveNowStatusEnumType",
				types.ParseReserveNowStatusEnumType,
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

// encodeReserveNow encodes ReserveNowRequest and ReserveNowResponse.
func encodeReserveNow(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reservenow.Request:
		return encodeMessage(
			sectionReserveNowRequest,
			fieldsReserveNowRequest(value),
			reservenow.NewRequest,
			formReserveNowRequest,
		)
	case reservenow.Response:
		return encodeMessage(
			sectionReserveNowResponse,
			fieldsReserveNowResponse(value),
			reservenow.NewResponse,
			formReserveNowResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsReserveNowRequest returns the fields of value.
func fieldsReserveNowRequest(
	value reservenow.Request,
) reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             value.Id(),
		ExpiryDateTime: value.ExpiryDateTime(),
		ConnectorType:  value.ConnectorType(),
		EvseId:         value.EvseId(),
		IdToken:        value.IdToken(),
		GroupIdToken:   value.GroupIdToken(),
		CustomData:     value.CustomData(),
	}
}

// fieldsReserveNowResponse returns the fields of value.
func fieldsReserveNowResponse(
	value reservenow.Response,
) reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formReserveNowRequest returns the JSON form of the fields of
// ReserveNowRequest.
func formReserveNowRequest(
	fields reservenow.RequestFields,
) reserveNowRequestJSON {
	return reserveNowRequestJSON{
		Id:             integerNumber(fields.Id),
		ExpiryDateTime: dateTimeText(fields.ExpiryDateTime),
		ConnectorType:  optionalEnum(fields.ConnectorType),
		EvseId:         optionalInteger(fields.EvseId),
		IdToken:        encodeIdTokenType(fields.IdToken),
		GroupIdToken:   optionalClass(fields.GroupIdToken, encodeIdTokenType),
		CustomData:     optionalCustomData(fields.CustomData),
	}
}

// formReserveNowResponse returns the JSON form of the fields of
// ReserveNowResponse.
func formReserveNowResponse(
	fields reservenow.ResponseFields,
) reserveNowResponseJSON {
	return reserveNowResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
