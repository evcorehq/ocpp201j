package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/unlockconnector"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of UnlockConnectorRequest and UnlockConnectorResponse in OCPP 2.0.1
// Part 2.
const (
	sectionUnlockConnectorRequest  = "Messages 1.62.1"
	sectionUnlockConnectorResponse = "Messages 1.62.2"
)

// unlockConnectorRequestJSON is the JSON form of UnlockConnectorRequest
// (Messages 1.62.1).
type unlockConnectorRequestJSON struct {
	EvseId      int32          `json:"evseId"`
	ConnectorId int32          `json:"connectorId"`
	CustomData  customDataJSON `json:"customData,omitempty"`
}

// unlockConnectorResponseJSON is the JSON form of UnlockConnectorResponse
// (Messages 1.62.2).
type unlockConnectorResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeUnlockConnector decodes UnlockConnectorRequest and
// UnlockConnectorResponse.
func decodeUnlockConnector(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *unlockconnector.Request:
		return true, decodeInto(
			target,
			payload,
			sectionUnlockConnectorRequest,
			readUnlockConnectorRequest,
			alwaysValid(unlockconnector.NewRequest),
		)
	case *unlockconnector.Response:
		return true, decodeInto(
			target,
			payload,
			sectionUnlockConnectorResponse,
			readUnlockConnectorResponse,
			unlockconnector.NewResponse,
		)
	default:
		return false, nil
	}
}

// readUnlockConnectorRequest reads the fields of UnlockConnectorRequest.
func readUnlockConnectorRequest(obj *object) unlockconnector.RequestFields {
	return unlockconnector.RequestFields{
		EvseId:      required(obj, "evseId", integer),
		ConnectorId: required(obj, "connectorId", integer),
		CustomData:  optional(obj, "customData", customData),
	}
}

// readUnlockConnectorResponse reads the fields of UnlockConnectorResponse.
func readUnlockConnectorResponse(obj *object) unlockconnector.ResponseFields {
	return unlockconnector.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("UnlockStatusEnumType", types.ParseUnlockStatusEnumType),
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

// encodeUnlockConnector encodes UnlockConnectorRequest and
// UnlockConnectorResponse.
func encodeUnlockConnector(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case unlockconnector.Request:
		return encodeMessage(
			sectionUnlockConnectorRequest,
			fieldsUnlockConnectorRequest(value),
			alwaysValid(unlockconnector.NewRequest),
			formUnlockConnectorRequest,
		)
	case unlockconnector.Response:
		return encodeMessage(
			sectionUnlockConnectorResponse,
			fieldsUnlockConnectorResponse(value),
			unlockconnector.NewResponse,
			formUnlockConnectorResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsUnlockConnectorRequest returns the fields of value.
func fieldsUnlockConnectorRequest(
	value unlockconnector.Request,
) unlockconnector.RequestFields {
	return unlockconnector.RequestFields{
		EvseId:      value.EvseId(),
		ConnectorId: value.ConnectorId(),
		CustomData:  value.CustomData(),
	}
}

// fieldsUnlockConnectorResponse returns the fields of value.
func fieldsUnlockConnectorResponse(
	value unlockconnector.Response,
) unlockconnector.ResponseFields {
	return unlockconnector.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formUnlockConnectorRequest returns the JSON form of the fields of
// UnlockConnectorRequest.
func formUnlockConnectorRequest(
	fields unlockconnector.RequestFields,
) unlockConnectorRequestJSON {
	return unlockConnectorRequestJSON{
		EvseId:      integerNumber(fields.EvseId),
		ConnectorId: integerNumber(fields.ConnectorId),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formUnlockConnectorResponse returns the JSON form of the fields of
// UnlockConnectorResponse.
func formUnlockConnectorResponse(
	fields unlockconnector.ResponseFields,
) unlockConnectorResponseJSON {
	return unlockConnectorResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
