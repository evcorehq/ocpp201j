package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/requeststarttransaction"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of RequestStartTransactionRequest and
// RequestStartTransactionResponse in OCPP 2.0.1 Part 2.
const (
	sectionRequestStartTransactionRequest  = "Messages 1.44.1"
	sectionRequestStartTransactionResponse = "Messages 1.44.2"
)

// requestStartTransactionRequestJSON is the JSON form of
// RequestStartTransactionRequest (Messages 1.44.1).
type requestStartTransactionRequestJSON struct {
	EvseId          *int32                   `json:"evseId,omitempty"`
	RemoteStartId   int32                    `json:"remoteStartId"`
	IdToken         idTokenTypeJSON          `json:"idToken"`
	ChargingProfile *chargingProfileTypeJSON `json:"chargingProfile,omitempty"`
	GroupIdToken    *idTokenTypeJSON         `json:"groupIdToken,omitempty"`
	CustomData      customDataJSON           `json:"customData,omitempty"`
}

// requestStartTransactionResponseJSON is the JSON form of
// RequestStartTransactionResponse (Messages 1.44.2).
type requestStartTransactionResponseJSON struct {
	Status        string              `json:"status"`
	TransactionId *string             `json:"transactionId,omitempty"`
	StatusInfo    *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData    customDataJSON      `json:"customData,omitempty"`
}

// decodeRequestStartTransaction decodes RequestStartTransactionRequest and
// RequestStartTransactionResponse.
func decodeRequestStartTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *requeststarttransaction.Request:
		return true, decodeInto(
			target,
			payload,
			sectionRequestStartTransactionRequest,
			readRequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		)
	case *requeststarttransaction.Response:
		return true, decodeInto(
			target,
			payload,
			sectionRequestStartTransactionResponse,
			readRequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		)
	default:
		return false, nil
	}
}

// readRequestStartTransactionRequest reads the fields of
// RequestStartTransactionRequest.
func readRequestStartTransactionRequest(
	obj *object,
) requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:        optional(obj, "evseId", integer),
		RemoteStartId: required(obj, "remoteStartId", integer),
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
		ChargingProfile: optional(
			obj,
			"chargingProfile",
			class(
				"ChargingProfileType",
				"Datatypes 2.10",
				readChargingProfileType,
				types.NewChargingProfileType,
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

// readRequestStartTransactionResponse reads the fields of
// RequestStartTransactionResponse.
func readRequestStartTransactionResponse(
	obj *object,
) requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"RequestStartStopStatusEnumType",
				types.ParseRequestStartStopStatusEnumType,
			),
		),
		TransactionId: optional(obj, "transactionId", identifierString36()),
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

// encodeRequestStartTransaction encodes RequestStartTransactionRequest and
// RequestStartTransactionResponse.
func encodeRequestStartTransaction(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case requeststarttransaction.Request:
		return encodeMessage(
			sectionRequestStartTransactionRequest,
			fieldsRequestStartTransactionRequest(value),
			requeststarttransaction.NewRequest,
			formRequestStartTransactionRequest,
		)
	case requeststarttransaction.Response:
		return encodeMessage(
			sectionRequestStartTransactionResponse,
			fieldsRequestStartTransactionResponse(value),
			requeststarttransaction.NewResponse,
			formRequestStartTransactionResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsRequestStartTransactionRequest returns the fields of value.
func fieldsRequestStartTransactionRequest(
	value requeststarttransaction.Request,
) requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:          value.EvseId(),
		RemoteStartId:   value.RemoteStartId(),
		IdToken:         value.IdToken(),
		ChargingProfile: value.ChargingProfile(),
		GroupIdToken:    value.GroupIdToken(),
		CustomData:      value.CustomData(),
	}
}

// fieldsRequestStartTransactionResponse returns the fields of value.
func fieldsRequestStartTransactionResponse(
	value requeststarttransaction.Response,
) requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status:        value.Status(),
		TransactionId: value.TransactionId(),
		StatusInfo:    value.StatusInfo(),
		CustomData:    value.CustomData(),
	}
}

// formRequestStartTransactionRequest returns the JSON form of the fields of
// RequestStartTransactionRequest.
func formRequestStartTransactionRequest(
	fields requeststarttransaction.RequestFields,
) requestStartTransactionRequestJSON {
	return requestStartTransactionRequestJSON{
		EvseId:        optionalInteger(fields.EvseId),
		RemoteStartId: integerNumber(fields.RemoteStartId),
		IdToken:       encodeIdTokenType(fields.IdToken),
		ChargingProfile: optionalClass(
			fields.ChargingProfile,
			encodeChargingProfileType,
		),
		GroupIdToken: optionalClass(fields.GroupIdToken, encodeIdTokenType),
		CustomData:   optionalCustomData(fields.CustomData),
	}
}

// formRequestStartTransactionResponse returns the JSON form of the fields of
// RequestStartTransactionResponse.
func formRequestStartTransactionResponse(
	fields requeststarttransaction.ResponseFields,
) requestStartTransactionResponseJSON {
	return requestStartTransactionResponseJSON{
		Status:        enum(fields.Status),
		TransactionId: optionalText(fields.TransactionId),
		StatusInfo:    optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}
