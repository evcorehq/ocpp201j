package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/requeststoptransaction"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of RequestStopTransactionRequest and RequestStopTransactionResponse
// in OCPP 2.0.1 Part 2.
const (
	sectionRequestStopTransactionRequest  = "Messages 1.45.1"
	sectionRequestStopTransactionResponse = "Messages 1.45.2"
)

// requestStopTransactionRequestJSON is the JSON form of
// RequestStopTransactionRequest (Messages 1.45.1).
type requestStopTransactionRequestJSON struct {
	TransactionId string         `json:"transactionId"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// requestStopTransactionResponseJSON is the JSON form of
// RequestStopTransactionResponse (Messages 1.45.2).
type requestStopTransactionResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeRequestStopTransaction decodes RequestStopTransactionRequest and
// RequestStopTransactionResponse.
func decodeRequestStopTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *requeststoptransaction.Request:
		return true, decodeInto(
			target,
			payload,
			sectionRequestStopTransactionRequest,
			readRequestStopTransactionRequest,
			alwaysValid(requeststoptransaction.NewRequest),
		)
	case *requeststoptransaction.Response:
		return true, decodeInto(
			target,
			payload,
			sectionRequestStopTransactionResponse,
			readRequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		)
	default:
		return false, nil
	}
}

// readRequestStopTransactionRequest reads the fields of
// RequestStopTransactionRequest.
func readRequestStopTransactionRequest(
	obj *object,
) requeststoptransaction.RequestFields {
	return requeststoptransaction.RequestFields{
		TransactionId: required(obj, "transactionId", identifierString36()),
		CustomData:    optional(obj, "customData", customData),
	}
}

// readRequestStopTransactionResponse reads the fields of
// RequestStopTransactionResponse.
func readRequestStopTransactionResponse(
	obj *object,
) requeststoptransaction.ResponseFields {
	return requeststoptransaction.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"RequestStartStopStatusEnumType",
				types.ParseRequestStartStopStatusEnumType,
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

// encodeRequestStopTransaction encodes RequestStopTransactionRequest and
// RequestStopTransactionResponse.
func encodeRequestStopTransaction(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case requeststoptransaction.Request:
		return encodeMessage(
			sectionRequestStopTransactionRequest,
			fieldsRequestStopTransactionRequest(value),
			alwaysValid(requeststoptransaction.NewRequest),
			formRequestStopTransactionRequest,
		)
	case requeststoptransaction.Response:
		return encodeMessage(
			sectionRequestStopTransactionResponse,
			fieldsRequestStopTransactionResponse(value),
			requeststoptransaction.NewResponse,
			formRequestStopTransactionResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsRequestStopTransactionRequest returns the fields of value.
func fieldsRequestStopTransactionRequest(
	value requeststoptransaction.Request,
) requeststoptransaction.RequestFields {
	return requeststoptransaction.RequestFields{
		TransactionId: value.TransactionId(),
		CustomData:    value.CustomData(),
	}
}

// fieldsRequestStopTransactionResponse returns the fields of value.
func fieldsRequestStopTransactionResponse(
	value requeststoptransaction.Response,
) requeststoptransaction.ResponseFields {
	return requeststoptransaction.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formRequestStopTransactionRequest returns the JSON form of the fields of
// RequestStopTransactionRequest.
func formRequestStopTransactionRequest(
	fields requeststoptransaction.RequestFields,
) requestStopTransactionRequestJSON {
	return requestStopTransactionRequestJSON{
		TransactionId: text(fields.TransactionId),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formRequestStopTransactionResponse returns the JSON form of the fields of
// RequestStopTransactionResponse.
func formRequestStopTransactionResponse(
	fields requeststoptransaction.ResponseFields,
) requestStopTransactionResponseJSON {
	return requestStopTransactionResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
