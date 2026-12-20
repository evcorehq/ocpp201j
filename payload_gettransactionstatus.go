package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/gettransactionstatus"
)

// Sections of GetTransactionStatusRequest and GetTransactionStatusResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetTransactionStatusRequest  = "Messages 1.27.1"
	sectionGetTransactionStatusResponse = "Messages 1.27.2"
)

// getTransactionStatusRequestJSON is the JSON form of
// GetTransactionStatusRequest (Messages 1.27.1).
type getTransactionStatusRequestJSON struct {
	TransactionId *string        `json:"transactionId,omitempty"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// getTransactionStatusResponseJSON is the JSON form of
// GetTransactionStatusResponse (Messages 1.27.2).
type getTransactionStatusResponseJSON struct {
	OngoingIndicator *bool          `json:"ongoingIndicator,omitempty"`
	MessagesInQueue  bool           `json:"messagesInQueue"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// decodeGetTransactionStatus decodes GetTransactionStatusRequest and
// GetTransactionStatusResponse.
func decodeGetTransactionStatus(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *gettransactionstatus.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetTransactionStatusRequest,
			readGetTransactionStatusRequest,
			alwaysValid(gettransactionstatus.NewRequest),
		)
	case *gettransactionstatus.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetTransactionStatusResponse,
			readGetTransactionStatusResponse,
			alwaysValid(gettransactionstatus.NewResponse),
		)
	default:
		return false, nil
	}
}

// readGetTransactionStatusRequest reads the fields of
// GetTransactionStatusRequest.
func readGetTransactionStatusRequest(
	obj *object,
) gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: optional(obj, "transactionId", identifierString36()),
		CustomData:    optional(obj, "customData", customData),
	}
}

// readGetTransactionStatusResponse reads the fields of
// GetTransactionStatusResponse.
func readGetTransactionStatusResponse(
	obj *object,
) gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: optional(obj, "ongoingIndicator", boolean),
		MessagesInQueue:  required(obj, "messagesInQueue", boolean),
		CustomData:       optional(obj, "customData", customData),
	}
}

// encodeGetTransactionStatus encodes GetTransactionStatusRequest and
// GetTransactionStatusResponse.
func encodeGetTransactionStatus(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case gettransactionstatus.Request:
		return encodeMessage(
			sectionGetTransactionStatusRequest,
			fieldsGetTransactionStatusRequest(value),
			alwaysValid(gettransactionstatus.NewRequest),
			formGetTransactionStatusRequest,
		)
	case gettransactionstatus.Response:
		return encodeMessage(
			sectionGetTransactionStatusResponse,
			fieldsGetTransactionStatusResponse(value),
			alwaysValid(gettransactionstatus.NewResponse),
			formGetTransactionStatusResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetTransactionStatusRequest returns the fields of value.
func fieldsGetTransactionStatusRequest(
	value gettransactionstatus.Request,
) gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: value.TransactionId(),
		CustomData:    value.CustomData(),
	}
}

// fieldsGetTransactionStatusResponse returns the fields of value.
func fieldsGetTransactionStatusResponse(
	value gettransactionstatus.Response,
) gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: value.OngoingIndicator(),
		MessagesInQueue:  value.MessagesInQueue(),
		CustomData:       value.CustomData(),
	}
}

// formGetTransactionStatusRequest returns the JSON form of the fields of
// GetTransactionStatusRequest.
func formGetTransactionStatusRequest(
	fields gettransactionstatus.RequestFields,
) getTransactionStatusRequestJSON {
	return getTransactionStatusRequestJSON{
		TransactionId: optionalText(fields.TransactionId),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formGetTransactionStatusResponse returns the JSON form of the fields of
// GetTransactionStatusResponse.
func formGetTransactionStatusResponse(
	fields gettransactionstatus.ResponseFields,
) getTransactionStatusResponseJSON {
	return getTransactionStatusResponseJSON{
		OngoingIndicator: fields.OngoingIndicator,
		MessagesInQueue:  fields.MessagesInQueue,
		CustomData:       optionalCustomData(fields.CustomData),
	}
}
