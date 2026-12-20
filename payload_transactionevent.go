package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/transactionevent"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of TransactionEventRequest and TransactionEventResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionTransactionEventRequest  = "Messages 1.60.1"
	sectionTransactionEventResponse = "Messages 1.60.2"
)

// transactionEventRequestJSON is the JSON form of TransactionEventRequest
// (Messages 1.60.1).
type transactionEventRequestJSON struct {
	EventType          string               `json:"eventType"`
	Timestamp          string               `json:"timestamp"`
	TriggerReason      string               `json:"triggerReason"`
	SeqNo              int32                `json:"seqNo"`
	Offline            *bool                `json:"offline,omitempty"`
	NumberOfPhasesUsed *int32               `json:"numberOfPhasesUsed,omitempty"`
	CableMaxCurrent    *int32               `json:"cableMaxCurrent,omitempty"`
	ReservationId      *int32               `json:"reservationId,omitempty"`
	TransactionInfo    transactionTypeJSON  `json:"transactionInfo"`
	IdToken            *idTokenTypeJSON     `json:"idToken,omitempty"`
	Evse               *evseTypeJSON        `json:"evse,omitempty"`
	MeterValue         []meterValueTypeJSON `json:"meterValue,omitempty"`
	CustomData         customDataJSON       `json:"customData,omitempty"`
}

// transactionEventResponseJSON is the JSON form of TransactionEventResponse
// (Messages 1.60.2).
type transactionEventResponseJSON struct {
	TotalCost              *json.Number            `json:"totalCost,omitempty"`
	ChargingPriority       *int32                  `json:"chargingPriority,omitempty"`
	IdTokenInfo            *idTokenInfoTypeJSON    `json:"idTokenInfo,omitempty"`
	UpdatedPersonalMessage *messageContentTypeJSON `json:"updatedPersonalMessage,omitempty"`
	CustomData             customDataJSON          `json:"customData,omitempty"`
}

// decodeTransactionEvent decodes TransactionEventRequest and
// TransactionEventResponse.
func decodeTransactionEvent(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *transactionevent.Request:
		return true, decodeInto(
			target,
			payload,
			sectionTransactionEventRequest,
			readTransactionEventRequest,
			transactionevent.NewRequest,
		)
	case *transactionevent.Response:
		return true, decodeInto(
			target,
			payload,
			sectionTransactionEventResponse,
			readTransactionEventResponse,
			transactionevent.NewResponse,
		)
	default:
		return false, nil
	}
}

// readTransactionEventRequest reads the fields of TransactionEventRequest.
//
//nolint:funlen // One line for each field of the message.
func readTransactionEventRequest(obj *object) transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType: required(
			obj,
			"eventType",
			fromText(
				"TransactionEventEnumType",
				types.ParseTransactionEventEnumType,
			),
		),
		Timestamp: required(obj, "timestamp", dateTime()),
		TriggerReason: required(
			obj,
			"triggerReason",
			fromText("TriggerReasonEnumType", types.ParseTriggerReasonEnumType),
		),
		SeqNo:              required(obj, "seqNo", integer),
		Offline:            optional(obj, "offline", boolean),
		NumberOfPhasesUsed: optional(obj, "numberOfPhasesUsed", integer),
		CableMaxCurrent:    optional(obj, "cableMaxCurrent", integer),
		ReservationId:      optional(obj, "reservationId", integer),
		TransactionInfo: required(
			obj,
			"transactionInfo",
			class(
				"TransactionType",
				"Datatypes 2.48",
				readTransactionType,
				types.NewTransactionType,
			),
		),
		IdToken: optional(
			obj,
			"idToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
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
		MeterValue: optionalList(
			obj,
			"meterValue",
			list(
				"MeterValueType",
				"0..*",
				class(
					"MeterValueType",
					"Datatypes 2.32",
					readMeterValueType,
					types.NewMeterValueType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readTransactionEventResponse reads the fields of TransactionEventResponse.
func readTransactionEventResponse(obj *object) transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:        optional(obj, "totalCost", decimal),
		ChargingPriority: optional(obj, "chargingPriority", integer),
		IdTokenInfo: optional(
			obj,
			"idTokenInfo",
			class(
				"IdTokenInfoType",
				"Datatypes 2.27",
				readIdTokenInfoType,
				types.NewIdTokenInfoType,
			),
		),
		UpdatedPersonalMessage: optional(
			obj,
			"updatedPersonalMessage",
			class(
				"MessageContentType",
				"Datatypes 2.30",
				readMessageContentType,
				types.NewMessageContentType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeTransactionEvent encodes TransactionEventRequest and
// TransactionEventResponse.
func encodeTransactionEvent(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case transactionevent.Request:
		return encodeMessage(
			sectionTransactionEventRequest,
			fieldsTransactionEventRequest(value),
			transactionevent.NewRequest,
			formTransactionEventRequest,
		)
	case transactionevent.Response:
		return encodeMessage(
			sectionTransactionEventResponse,
			fieldsTransactionEventResponse(value),
			transactionevent.NewResponse,
			formTransactionEventResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsTransactionEventRequest returns the fields of value.
func fieldsTransactionEventRequest(
	value transactionevent.Request,
) transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:          value.EventType(),
		Timestamp:          value.Timestamp(),
		TriggerReason:      value.TriggerReason(),
		SeqNo:              value.SeqNo(),
		Offline:            value.Offline(),
		NumberOfPhasesUsed: value.NumberOfPhasesUsed(),
		CableMaxCurrent:    value.CableMaxCurrent(),
		ReservationId:      value.ReservationId(),
		TransactionInfo:    value.TransactionInfo(),
		IdToken:            value.IdToken(),
		Evse:               value.Evse(),
		MeterValue:         value.MeterValue(),
		CustomData:         value.CustomData(),
	}
}

// fieldsTransactionEventResponse returns the fields of value.
func fieldsTransactionEventResponse(
	value transactionevent.Response,
) transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              value.TotalCost(),
		ChargingPriority:       value.ChargingPriority(),
		IdTokenInfo:            value.IdTokenInfo(),
		UpdatedPersonalMessage: value.UpdatedPersonalMessage(),
		CustomData:             value.CustomData(),
	}
}

// formTransactionEventRequest returns the JSON form of the fields of
// TransactionEventRequest.
func formTransactionEventRequest(
	fields transactionevent.RequestFields,
) transactionEventRequestJSON {
	return transactionEventRequestJSON{
		EventType:          enum(fields.EventType),
		Timestamp:          dateTimeText(fields.Timestamp),
		TriggerReason:      enum(fields.TriggerReason),
		SeqNo:              integerNumber(fields.SeqNo),
		Offline:            fields.Offline,
		NumberOfPhasesUsed: optionalInteger(fields.NumberOfPhasesUsed),
		CableMaxCurrent:    optionalInteger(fields.CableMaxCurrent),
		ReservationId:      optionalInteger(fields.ReservationId),
		TransactionInfo:    encodeTransactionType(fields.TransactionInfo),
		IdToken:            optionalClass(fields.IdToken, encodeIdTokenType),
		Evse:               optionalClass(fields.Evse, encodeEVSEType),
		MeterValue:         listOf(fields.MeterValue, encodeMeterValueType),
		CustomData:         optionalCustomData(fields.CustomData),
	}
}

// formTransactionEventResponse returns the JSON form of the fields of
// TransactionEventResponse.
func formTransactionEventResponse(
	fields transactionevent.ResponseFields,
) transactionEventResponseJSON {
	return transactionEventResponseJSON{
		TotalCost:        optionalDecimal(fields.TotalCost),
		ChargingPriority: optionalInteger(fields.ChargingPriority),
		IdTokenInfo: optionalClass(
			fields.IdTokenInfo,
			encodeIdTokenInfoType,
		),
		UpdatedPersonalMessage: optionalClass(
			fields.UpdatedPersonalMessage,
			encodeMessageContentType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
