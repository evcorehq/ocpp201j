package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/costupdated"
)

// Sections of CostUpdatedRequest and CostUpdatedResponse in OCPP 2.0.1 Part 2.
const (
	sectionCostUpdatedRequest  = "Messages 1.11.1"
	sectionCostUpdatedResponse = "Messages 1.11.2"
)

// costUpdatedRequestJSON is the JSON form of CostUpdatedRequest (Messages
// 1.11.1).
type costUpdatedRequestJSON struct {
	TotalCost     json.Number    `json:"totalCost"`
	TransactionId string         `json:"transactionId"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// costUpdatedResponseJSON is the JSON form of CostUpdatedResponse (Messages
// 1.11.2).
type costUpdatedResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeCostUpdated decodes CostUpdatedRequest and CostUpdatedResponse.
func decodeCostUpdated(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *costupdated.Request:
		return true, decodeInto(
			target,
			payload,
			sectionCostUpdatedRequest,
			readCostUpdatedRequest,
			costupdated.NewRequest,
		)
	case *costupdated.Response:
		return true, decodeInto(
			target,
			payload,
			sectionCostUpdatedResponse,
			readCostUpdatedResponse,
			alwaysValid(costupdated.NewResponse),
		)
	default:
		return false, nil
	}
}

// readCostUpdatedRequest reads the fields of CostUpdatedRequest.
func readCostUpdatedRequest(obj *object) costupdated.RequestFields {
	return costupdated.RequestFields{
		TotalCost:     required(obj, "totalCost", decimal),
		TransactionId: required(obj, "transactionId", identifierString36()),
		CustomData:    optional(obj, "customData", customData),
	}
}

// readCostUpdatedResponse reads the fields of CostUpdatedResponse.
func readCostUpdatedResponse(obj *object) costupdated.ResponseFields {
	return costupdated.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeCostUpdated encodes CostUpdatedRequest and CostUpdatedResponse.
func encodeCostUpdated(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case costupdated.Request:
		return encodeMessage(
			sectionCostUpdatedRequest,
			fieldsCostUpdatedRequest(value),
			costupdated.NewRequest,
			formCostUpdatedRequest,
		)
	case costupdated.Response:
		return encodeMessage(
			sectionCostUpdatedResponse,
			fieldsCostUpdatedResponse(value),
			alwaysValid(costupdated.NewResponse),
			formCostUpdatedResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsCostUpdatedRequest returns the fields of value.
func fieldsCostUpdatedRequest(
	value costupdated.Request,
) costupdated.RequestFields {
	return costupdated.RequestFields{
		TotalCost:     value.TotalCost(),
		TransactionId: value.TransactionId(),
		CustomData:    value.CustomData(),
	}
}

// fieldsCostUpdatedResponse returns the fields of value.
func fieldsCostUpdatedResponse(
	value costupdated.Response,
) costupdated.ResponseFields {
	return costupdated.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formCostUpdatedRequest returns the JSON form of the fields of
// CostUpdatedRequest.
func formCostUpdatedRequest(
	fields costupdated.RequestFields,
) costUpdatedRequestJSON {
	return costUpdatedRequestJSON{
		TotalCost:     decimalNumber(fields.TotalCost),
		TransactionId: text(fields.TransactionId),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formCostUpdatedResponse returns the JSON form of the fields of
// CostUpdatedResponse.
func formCostUpdatedResponse(
	fields costupdated.ResponseFields,
) costUpdatedResponseJSON {
	return costUpdatedResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
